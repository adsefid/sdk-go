package adsefid

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestEscapeQuotes(t *testing.T) {
	tests := []struct{ in, want string }{
		{"plain.txt", "plain.txt"},
		{`quo"te.txt`, `quo\"te.txt`},
		{`back\slash.txt`, `back\\slash.txt`},
		{`both"\.txt`, `both\"\\.txt`},
	}
	for _, tc := range tests {
		if got := escapeQuotes(tc.in); got != tc.want {
			t.Errorf("escapeQuotes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMessengerUploadRejectsOversizedFile(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantErr bool
	}{
		{"exactly the limit", MaxMessengerFileBytes, false},
		{"one byte over", MaxMessengerFileBytes + 1, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newTestClient(t, jsonHandler(200, []byte(`{"status":"success","data":{"file_id":"18dc580b-c598-4649-b2f4-dde1e5e35a57"}}`)))
			_, err := client.Messenger.UploadFile(context.Background(), bytes.NewReader(make([]byte, tc.size)), "a.pdf", "application/pdf")
			var verr *ValidationError
			if tc.wantErr {
				if !errors.As(err, &verr) || len(*requests) != 0 {
					t.Fatalf("want a *ValidationError and no request, got %v (%d requests)", err, len(*requests))
				}
				return
			}
			if err != nil {
				t.Fatalf("UploadFile: %v", err)
			}
		})
	}
}

func TestResponseBodyIsBounded(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write(bytes.Repeat([]byte(" "), maxResponseBytes+10))
	})
	_, err := client.User.GetInfo(context.Background())
	var terr *TransportError
	if !errors.As(err, &terr) {
		t.Fatalf("want a *TransportError, got %v", err)
	}
}

func TestMoneyKeepsExactDecimalText(t *testing.T) {
	body := []byte(`{"status":"success","data":{"name":"n","company_name":null,"credit_left":1250000.10,"email":null,"phone":null,"account_status":"active"}}`)
	client, _ := newTestClient(t, jsonHandler(200, body))
	info, err := client.User.GetInfo(context.Background())
	if err != nil {
		t.Fatalf("GetInfo: %v", err)
	}
	if info.CreditLeft != "1250000.10" {
		t.Errorf("credit_left = %q, want exact wire text", info.CreditLeft)
	}
}

func TestTemplateRejectsNonFiniteNumber(t *testing.T) {
	client, requests := newTestClient(t, jsonHandler(200, []byte(`{}`)))
	_, err := client.SMS.SendTemplate(context.Background(), &SendTemplateSmsRequest{
		TemplateID: "t", Receptor: "09120000000", LineNumber: "3000",
		Parameters: map[string]TemplateParameterValue{"n": NumberParam(math.NaN())},
	})
	var verr *ValidationError
	if !errors.As(err, &verr) || len(*requests) != 0 {
		t.Fatalf("want a *ValidationError and no request, got %v", err)
	}
}

func TestErrorMappingWithoutEnvelope(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		body      string
		wantCode  WebServiceResponseCode
		wantName  string
		wantLimit bool
	}{
		{"html 502", 502, "<html>bad gateway</html>", webServiceResponseCodeUnknown, "UNKNOWN_ERROR", false},
		{"bare 429", 429, "", WebServiceResponseCodeRequestLimitReached, "RATE_LIMITED", true},
		{"429 with other code", 429, `{"status":"error","error":{"code":2024,"name":"INVALID_PARAMETER"}}`, 2024, "INVALID_PARAMETER", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newTestClient(t, jsonHandler(tc.status, []byte(tc.body)))
			_, err := client.User.GetInfo(context.Background())
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("want an *APIError, got %v", err)
			}
			if apiErr.Code != tc.wantCode || apiErr.Name != tc.wantName {
				t.Errorf("code/name = %d/%s", apiErr.Code, apiErr.Name)
			}
			if _, isLimit := IsRateLimitError(err); isLimit != tc.wantLimit {
				t.Errorf("rate limit = %v, want %v", isLimit, tc.wantLimit)
			}
		})
	}
}

func TestStatusLookupUsesQueryWithCombinedDistinctLimit(t *testing.T) {
	for _, area := range []string{"sms", "messenger"} {
		for _, count := range []int{0, 2000, 2001} {
			t.Run(fmt.Sprintf("%s/%d", area, count), func(t *testing.T) {
				client, requests := newTestClient(t, jsonHandler(200, []byte(`{"status":"success","data":{"receptors":[]}}`)))
				var messages, locals []string
				for i := 0; i < count/2; i++ {
					messages = append(messages, fmt.Sprintf("0195ff8c-55aa-7e74-a337-%012d", i))
				}
				for i := 0; i < count-count/2; i++ {
					locals = append(locals, fmt.Sprintf("local-%d", i))
				}
				repeated := append(append([]string{}, messages...), messages...)
				var err error
				if area == "sms" {
					_, err = client.SMS.GetStatus(context.Background(), &GetSmsStatusRequest{MessageIDs: repeated, LocalIDs: locals})
				} else {
					_, err = client.Messenger.GetStatus(context.Background(), &GetMessengerStatusRequest{MessageIDs: repeated, LocalIDs: locals})
				}
				if count == 0 || count > 2000 {
					var validation *ValidationError
					if !errors.As(err, &validation) || len(*requests) != 0 {
						t.Fatalf("expected local validation, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				request := onlyRequest(t, requests)
				var body GetSmsStatusRequest
				if err := json.Unmarshal(request.Body, &body); err != nil {
					t.Fatal(err)
				}
				if request.Method != "QUERY" || request.RawQuery != "" || request.Path != "/v1/"+area+"/status" ||
					!reflect.DeepEqual(body.MessageIDs, messages) || !reflect.DeepEqual(body.LocalIDs, locals) ||
					request.Header.Get("Content-Type") != "application/json" {
					t.Fatal("status must send deduplicated arrays in one QUERY JSON body")
				}
			})
		}
	}
}

func TestBaseURLPathIsKept(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"status":"success","data":{"name":"n","company_name":null,"credit_left":1,"email":null,"phone":null,"account_status":"active"}}`))
	}))
	defer srv.Close()
	client, err := NewClient("k", WithBaseURL(srv.URL+"/webservice/api/"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.User.GetInfo(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/webservice/api/v1/user/info" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestGetRequestTargetLimitBoundary(t *testing.T) {
	const prefix = "/v1/sms/receive?line_number="
	for _, tc := range []struct {
		name       string
		basePath   string
		extra      int
		wantReject bool
	}{
		{"exactly 8000", "", 0, false},
		{"8001", "", 1, true},
		{"base path counts toward the limit", "/webservice/api", 1, true},
		{"base path at the limit", "/webservice/api", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var seen int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				seen++
				_, _ = w.Write([]byte(`{"status":"success","data":{"messages":[]}}`))
			}))
			defer srv.Close()
			client, err := NewClient("k", WithBaseURL(srv.URL+tc.basePath))
			if err != nil {
				t.Fatal(err)
			}
			lineNumber := strings.Repeat("a", maxRequestTargetLength-len(tc.basePath)-len(prefix)+tc.extra)
			_, err = client.SMS.GetReceived(context.Background(), &GetReceivedSmsRequest{LineNumber: lineNumber})
			var validation *ValidationError
			if tc.wantReject {
				if !errors.As(err, &validation) || seen != 0 {
					t.Fatalf("want a *ValidationError and no request, got %v (%d requests)", err, seen)
				}
				return
			}
			if err != nil || seen != 1 {
				t.Fatalf("want one accepted request, got %v (%d requests)", err, seen)
			}
		})
	}
}

func TestUploadRejectsHeaderInjection(t *testing.T) {
	for _, tc := range []struct{ name, fileName, contentType string }{
		{"newline in file name", "a.png\r\nX-Injected: 1", "image/png"},
		{"carriage return in file name", "a\rb.png", "image/png"},
		{"NUL in file name", "a\x00b.png", "image/png"},
		{"newline in content type", "a.png", "image/png\r\nX-Injected: 1"},
		{"NUL in content type", "a.png", "image/png\x00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newTestClient(t, jsonHandler(200, []byte(`{"status":"success","data":{"file_id":"f"}}`)))
			_, err := client.Messenger.UploadFile(context.Background(), strings.NewReader("x"), tc.fileName, tc.contentType)
			var validation *ValidationError
			if !errors.As(err, &validation) || len(*requests) != 0 {
				t.Fatalf("want a *ValidationError and no request, got %v (%d requests)", err, len(*requests))
			}
		})
	}
}
