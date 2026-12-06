package adsefid

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

const (
	// MaxMessengerFileBytes is the largest file content the Messenger upload
	// endpoint accepts: 15 MiB, inclusive. Multipart framing is not counted.
	MaxMessengerFileBytes = 15 * 1024 * 1024

	maxResponseBytes = 16 * 1024 * 1024

	// methodQuery is the HTTP QUERY method the status lookups use to carry a
	// JSON body on a safe request. net/http has no constant for it.
	methodQuery = "QUERY"

	// maxRequestTargetLength is the longest path-and-query the SDK sends. The
	// service sits behind a proxy that rejects request lines over 8 KiB with an
	// HTML 414, so a GET with a very long ID list is refused locally with a
	// *ValidationError instead.
	maxRequestTargetLength = 8000
)

// doGet performs a single-attempt GET request against path (which may already
// contain a query string) and decodes the envelope into the wire type W, then
// builds the public type R from it.
func doGet[W, R any, P builder[W, R]](ctx context.Context, c *Client, path string) (R, error) {
	return doRequest[W, R, P](ctx, c, http.MethodGet, path, "", nil)
}

// doJSON performs a single-attempt request with a JSON-encoded body
// and decodes the response as doGet does.
func doJSON[W, R any, P builder[W, R]](ctx context.Context, c *Client, method, path string, body any) (R, error) {
	var zero R
	encoded, err := json.Marshal(body)
	if err != nil {
		return zero, &TransportError{Message: "failed to encode request body", Err: err}
	}
	return doRequest[W, R, P](ctx, c, method, path, "application/json", bytes.NewReader(encoded))
}

// doPostMultipart performs a single-attempt multipart/form-data POST request
// uploading r under the "file" form field, and decodes the response as doGet does.
func doPostMultipart[W, R any, P builder[W, R]](ctx context.Context, c *Client, path, fileName, contentType string, r io.Reader) (R, error) {
	var zero R

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	partHeader := make(map[string][]string)
	partHeader["Content-Disposition"] = []string{
		fmt.Sprintf(`form-data; name="file"; filename="%s"`, escapeQuotes(fileName)),
	}
	if contentType != "" {
		partHeader["Content-Type"] = []string{contentType}
	}

	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return zero, &TransportError{Message: "failed to build multipart request body", Err: err}
	}
	written, err := io.Copy(part, io.LimitReader(r, MaxMessengerFileBytes+1))
	if err != nil {
		return zero, &TransportError{Message: "failed to read the file to upload", Err: err}
	}
	if written > MaxMessengerFileBytes {
		return zero, &ValidationError{Field: "file", Message: "exceeds the maximum allowed size of 15 MiB"}
	}
	if err := writer.Close(); err != nil {
		return zero, &TransportError{Message: "failed to finalize multipart request body", Err: err}
	}

	return doRequest[W, R, P](ctx, c, http.MethodPost, path, writer.FormDataContentType(), &buf)
}

var quoteEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

func escapeQuotes(s string) string {
	return quoteEscaper.Replace(s)
}

// doRequest is the single choke point for every HTTP call this SDK makes. It
// never retries: exactly one HTTP request is sent per call.
func doRequest[W, R any, P builder[W, R]](ctx context.Context, c *Client, method, path, contentType string, body io.Reader) (R, error) {
	var zero R

	if method == http.MethodGet {
		if length := len(c.basePath) + len(path); length > maxRequestTargetLength {
			return zero, &ValidationError{
				Message: fmt.Sprintf("the request URL is %d characters long, over the %d the service accepts; send fewer IDs per call", length, maxRequestTargetLength),
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return zero, &TransportError{Message: "failed to build the HTTP request", Err: err}
	}
	req.Header.Set("X-API-KEY", c.apiKey)
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil && errors.Is(err, ctxErr) {
			return zero, &TransportError{Message: "request canceled or timed out", Err: err}
		}
		return zero, &TransportError{Message: "a transport-level error occurred while calling the adsefid.com API", Err: err}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return zero, &TransportError{Message: "failed to read the response body", Err: err}
	}
	if len(respBody) > maxResponseBytes {
		return zero, &TransportError{Message: "the response body exceeds the maximum supported size"}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var envelope successEnvelope[W]
		if err := json.Unmarshal(respBody, &envelope); err != nil {
			return zero, &TransportError{Message: "failed to decode a successful adsefid.com API response", Err: err}
		}
		if envelope.Status == statusError {
			if payload := decodeErrorPayload(respBody); payload != nil {
				return zero, newAPIError(resp.StatusCode, payload)
			}
			return zero, &TransportError{Message: "the adsefid.com API returned an error status without an error object"}
		}
		if envelope.Status != statusSuccess || envelope.Data == nil {
			return zero, &TransportError{Message: "the adsefid.com API returned a malformed success envelope"}
		}
		return P(envelope.Data).build()
	}

	return zero, mapErrorResponse(resp.StatusCode, respBody)
}

func mapErrorResponse(httpStatusCode int, respBody []byte) error {
	payload := decodeErrorPayload(respBody)
	if payload == nil {
		apiErr := &APIError{
			Code:           webServiceResponseCodeUnknown,
			Name:           "UNKNOWN_ERROR",
			HTTPStatusCode: httpStatusCode,
		}
		if httpStatusCode == http.StatusTooManyRequests {
			apiErr.Code = WebServiceResponseCodeRequestLimitReached
			apiErr.Name = "RATE_LIMITED"
			return &RateLimitError{APIError: apiErr}
		}
		return apiErr
	}
	return newAPIError(httpStatusCode, payload)
}

// decodeErrorPayload returns the error object of a full error envelope, or
// nil when body is not one.
func decodeErrorPayload(body []byte) *errorPayload {
	var envelope errorEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil
	}
	if payload := envelope.Error; payload != nil && payload.Code != nil && payload.Name != nil {
		return payload
	}
	return nil
}

func newAPIError(httpStatusCode int, payload *errorPayload) error {
	code := WebServiceResponseCode(*payload.Code)
	apiErr := &APIError{
		Code:           code,
		Name:           *payload.Name,
		HTTPStatusCode: httpStatusCode,
		Details:        payload.Details,
	}

	if code == WebServiceResponseCodeMessageLimitReached || code == WebServiceResponseCodeRequestLimitReached || httpStatusCode == http.StatusTooManyRequests {
		return &RateLimitError{APIError: apiErr}
	}

	return apiErr
}
