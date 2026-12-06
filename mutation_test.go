package adsefid

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// bodyRoundTripper answers every request with a fixed status and body, in
// memory, so the mutation walk and the fuzz targets stay fast.
type bodyRoundTripper struct {
	status int
	body   []byte
}

func (rt bodyRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: rt.status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(rt.body)),
		Request:    req,
	}, nil
}

func newStubClient(tb testing.TB, status int, body []byte) *Client {
	tb.Helper()
	client, err := NewClient(testAPIKey, WithHTTPClient(&http.Client{Transport: bodyRoundTripper{status: status, body: body}}))
	if err != nil {
		tb.Fatalf("NewClient: %v", err)
	}
	return client
}

// endpointCalls maps each success fixture to a call of the endpoint it answers.
var endpointCalls = []struct {
	fixture string
	call    func(context.Context, *Client) error
}{
	{"envelopes/sms.send_single.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.SMS.SendSingle(ctx, &SendSingleSmsRequest{Receptor: "r", LineNumber: "l", Message: "m"})
		return err
	}},
	{"envelopes/sms.send_bulk.partial_success.json", func(ctx context.Context, c *Client) error {
		_, err := c.SMS.SendBulk(ctx, &SendBulkSmsRequest{Receptors: []BulkSmsReceptor{{Receptor: "r"}}, Message: "m", LineNumber: "l"})
		return err
	}},
	{"envelopes/sms.send_p2p.partial_success.json", func(ctx context.Context, c *Client) error {
		_, err := c.SMS.SendP2P(ctx, &SendP2PSmsRequest{Messages: []P2PSmsMessage{{Receptor: "r", Message: "m"}}, LineNumber: "l"})
		return err
	}},
	{"envelopes/sms.send_template.success.json", callSmsTemplate},
	{"envelopes/sms.send_template.live.json", callSmsTemplate},
	{"envelopes/sms.get_status.success.json", callSmsStatus},
	{"envelopes/sms.get_status.live.json", callSmsStatus},
	{"envelopes/sms.cancel.success.json", callSmsCancel},
	{"envelopes/cancel.partial_success.json", callSmsCancel},
	{"envelopes/sms.get_received.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.SMS.GetReceived(ctx, &GetReceivedSmsRequest{LineNumber: "l"})
		return err
	}},
	{"envelopes/messenger.send_single.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.Messenger.SendSingle(ctx, &SendSingleMessengerRequest{Message: "m", Receptor: "r", Profile: "p"})
		return err
	}},
	{"envelopes/messenger.send_bulk.success.json", callMessengerBulk},
	{"envelopes/messenger.send_bulk.partial_success.json", callMessengerBulk},
	{"envelopes/messenger.send_p2p.success.json", callMessengerP2P},
	{"envelopes/messenger.send_p2p.partial_success.json", callMessengerP2P},
	{"envelopes/messenger.send_template.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.Messenger.SendTemplate(ctx, &SendTemplateMessengerRequest{TemplateID: "t", Receptor: "r", Profile: "p"})
		return err
	}},
	{"envelopes/messenger.upload_file.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.Messenger.UploadFile(ctx, strings.NewReader("x"), "a.png", "image/png")
		return err
	}},
	{"envelopes/messenger.get_status.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.Messenger.GetStatus(ctx, &GetMessengerStatusRequest{MessageIDs: []string{"m"}})
		return err
	}},
	{"envelopes/messenger.cancel.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.Messenger.Cancel(ctx, &CancelMessengerRequest{MessageIDs: []string{"m"}})
		return err
	}},
	{"envelopes/user.get_info.success.json", callUserInfo},
	{"envelopes/user.get_info.live.json", callUserInfo},
	{"envelopes/user.get_lines.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.User.GetLines(ctx)
		return err
	}},
	{"envelopes/user.get_profiles.success.json", func(ctx context.Context, c *Client) error {
		_, err := c.User.GetProfiles(ctx)
		return err
	}},
	{"envelopes/user.get_templates.success.json", callUserTemplates},
	{"envelopes/user.get_templates.live.json", callUserTemplates},
	{"envelopes/user.get_templates.unknown_type.json", callUserTemplates},
}

func callSmsTemplate(ctx context.Context, c *Client) error {
	_, err := c.SMS.SendTemplate(ctx, &SendTemplateSmsRequest{TemplateID: "t", Receptor: "r", LineNumber: "l"})
	return err
}

func callSmsStatus(ctx context.Context, c *Client) error {
	_, err := c.SMS.GetStatus(ctx, &GetSmsStatusRequest{MessageIDs: []string{"m"}})
	return err
}

func callSmsCancel(ctx context.Context, c *Client) error {
	_, err := c.SMS.Cancel(ctx, &CancelSmsRequest{MessageIDs: []string{"m"}})
	return err
}

func callMessengerBulk(ctx context.Context, c *Client) error {
	_, err := c.Messenger.SendBulk(ctx, &SendBulkMessengerRequest{Receptors: []BulkMessengerReceptor{{Receptor: "r"}}, Message: "m", Profile: "p"})
	return err
}

func callMessengerP2P(ctx context.Context, c *Client) error {
	_, err := c.Messenger.SendP2P(ctx, &SendP2PMessengerRequest{Receptors: []P2PMessengerReceptor{{Receptor: "r", Message: "m"}}, Profile: "p"})
	return err
}

func callUserInfo(ctx context.Context, c *Client) error {
	_, err := c.User.GetInfo(ctx)
	return err
}

func callUserTemplates(ctx context.Context, c *Client) error {
	_, err := c.User.GetTemplates(ctx, nil)
	return err
}

type outcome int

const (
	outcomeAny outcome = iota
	outcomeSuccess
	outcomeTransportError
)

type operation string

const (
	opDelete      operation = "delete"
	opNull        operation = "null"
	opString      operation = "string"
	opNumber      operation = "number"
	opBool        operation = "bool"
	opEmptyArray  operation = "empty array"
	opEmptyObject operation = "empty object"
	opJunkDate    operation = "junk date"
)

const (
	junkString = "~junk~"
	junkDate   = "2026-13-45T99:99:99Z"
)

var (
	nullableKeys = map[string]bool{
		"local_id": true, "send_time": true, "delivery_time": true, "expiry_date": true,
		"description": true, "company_name": true, "email": true, "phone": true,
	}
	mutationOperations = []operation{opDelete, opNull, opString, opNumber, opBool, opEmptyArray, opEmptyObject, opJunkDate}
)

// expectedOutcome is the rule the strict decoding must follow, derived from the
// documented required and nullable response members. path is never empty.
func expectedOutcome(fixture string, path []any, op operation, original any) outcome {
	last := path[len(path)-1]
	key, _ := last.(string)
	_, isIndex := last.(int)
	parent := ""
	if len(path) > 1 {
		parent, _ = path[len(path)-2].(string)
	}
	inArray := false
	for _, step := range path {
		if _, ok := step.(int); ok {
			inArray = true
		}
	}
	mapEntry := parent == "counts" || parent == "parameters"
	isCancel := strings.Contains(fixture, "cancel")
	// message_id is null for a rejected bulk or P2P item and for an unmatched
	// cancellation id, but a status item and a single send always carry one.
	nullable := nullableKeys[key] || (key == "message_id" && inArray && !strings.Contains(fixture, "get_status"))
	optionalLineSelector := key == "line_selector" && !strings.Contains(fixture, "get_lines")
	_, originalIsObject := original.(map[string]any)
	_, originalIsArray := original.([]any)

	switch op {
	case opDelete:
		switch {
		case len(path) == 1:
			return outcomeTransportError
		case isIndex || mapEntry:
			return outcomeSuccess
		case isCancel && key == "message_id":
			return outcomeTransportError
		case nullable || optionalLineSelector:
			return outcomeSuccess
		}
		return outcomeTransportError
	case opNull:
		switch {
		case original == nil:
			return outcomeSuccess
		case mapEntry:
			return outcomeTransportError
		case optionalLineSelector:
			return outcomeAny
		case nullable:
			return outcomeSuccess
		}
		return outcomeTransportError
	case opEmptyArray:
		if originalIsArray {
			return outcomeSuccess
		}
		return outcomeTransportError
	case opEmptyObject:
		if originalIsObject && (key == "counts" || key == "parameters") {
			return outcomeSuccess
		}
		return outcomeTransportError
	}
	return outcomeTransportError
}

// mutationApplies reports whether op changes original into a value of a
// different kind; same-kind replacements are valid JSON for the field.
func mutationApplies(fixture string, path []any, op operation, original any) bool {
	if original == nil && op != opDelete && op != opNull {
		return false
	}
	parent := ""
	if len(path) > 1 {
		parent, _ = path[len(path)-2].(string)
	}
	switch typed := original.(type) {
	case string:
		if op == opString {
			return false
		}
		if op == opJunkDate {
			_, err := time.Parse(time.RFC3339Nano, typed)
			return err == nil
		}
	case json.Number:
		if op == opNumber {
			return false
		}
	case bool:
		if op == opBool {
			return false
		}
	}
	if op == opJunkDate {
		return false
	}
	// A template parameter value may be a string or a number.
	if parent == "parameters" && strings.Contains(fixture, "send_template") && (op == opString || op == opNumber) {
		return false
	}
	return true
}

func mutationValue(op operation) any {
	switch op {
	case opString:
		return junkString
	case opNumber:
		return json.Number("12345")
	case opBool:
		return true
	case opEmptyArray:
		return []any{}
	case opEmptyObject:
		return map[string]any{}
	case opJunkDate:
		return junkDate
	}
	return nil
}

func decodeFixtureJSON(t testing.TB, body []byte) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return root
}

func cloneJSON(t testing.TB, root any) any {
	t.Helper()
	encoded, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	return decodeFixtureJSON(t, encoded)
}

type jsonPath struct {
	path     []any
	original any
}

func collectPaths(node any, prefix []any, out *[]jsonPath) {
	switch typed := node.(type) {
	case map[string]any:
		for key, child := range typed {
			path := append(append([]any{}, prefix...), key)
			*out = append(*out, jsonPath{path, child})
			collectPaths(child, path, out)
		}
	case []any:
		for i, child := range typed {
			path := append(append([]any{}, prefix...), i)
			*out = append(*out, jsonPath{path, child})
			collectPaths(child, path, out)
		}
	}
}

// rewrite applies change to the node at path and returns the (possibly
// reallocated) root. A change returns remove=true to delete the node.
func rewrite(node any, path []any, change func() (value any, remove bool)) any {
	switch typed := node.(type) {
	case map[string]any:
		key := path[0].(string)
		if len(path) > 1 {
			typed[key] = rewrite(typed[key], path[1:], change)
		} else if value, remove := change(); remove {
			delete(typed, key)
		} else {
			typed[key] = value
		}
	case []any:
		index := path[0].(int)
		if len(path) > 1 {
			typed[index] = rewrite(typed[index], path[1:], change)
		} else if value, remove := change(); remove {
			return append(typed[:index:index], typed[index+1:]...)
		} else {
			typed[index] = value
		}
	}
	return node
}

func formatPath(path []any) string {
	parts := make([]string, len(path))
	for i, step := range path {
		parts[i] = fmt.Sprint(step)
	}
	return strings.Join(parts, ".")
}

func classify(err error) outcome {
	var transport *TransportError
	switch {
	case err == nil:
		return outcomeSuccess
	case errors.As(err, &transport):
		return outcomeTransportError
	}
	return outcomeAny
}

// TestSuccessBodyMutations walks every golden success envelope and checks the
// strict decoding: a deleted required field, a wrong type, a bad timestamp or a
// truncated body is a *TransportError, while a null or absent nullable field
// still decodes. It is deterministic and runs in memory.
func TestSuccessBodyMutations(t *testing.T) {
	for _, endpoint := range endpointCalls {
		t.Run(endpoint.fixture, func(t *testing.T) {
			original := mustFixture(t, endpoint.fixture)
			run := func(body []byte) error {
				return endpoint.call(context.Background(), newStubClient(t, http.StatusOK, body))
			}

			if err := run(original); err != nil {
				t.Fatalf("the unmodified fixture must decode: %v", err)
			}

			var paths []jsonPath
			collectPaths(decodeFixtureJSON(t, original), nil, &paths)
			if len(paths) == 0 {
				t.Fatal("fixture has no fields")
			}

			for _, target := range paths {
				for _, op := range mutationOperations {
					if !mutationApplies(endpoint.fixture, target.path, op, target.original) {
						continue
					}
					want := expectedOutcome(endpoint.fixture, target.path, op, target.original)
					root := cloneJSON(t, decodeFixtureJSON(t, original))
					root = rewrite(root, target.path, func() (any, bool) { return mutationValue(op), op == opDelete })
					body, err := json.Marshal(root)
					if err != nil {
						t.Fatal(err)
					}
					got := classify(run(body))
					if got == outcomeAny {
						t.Errorf("%s at %s: got a non-transport error, want a decode result", op, formatPath(target.path))
						continue
					}
					if want != outcomeAny && got != want {
						t.Errorf("%s at %s: got outcome %d, want %d (1 = success, 2 = transport error)", op, formatPath(target.path), got, want)
					}
				}
			}

			trimmed := bytes.TrimRight(original, " \r\n\t")
			for length := 0; length < len(trimmed); length++ {
				if classify(run(trimmed[:length])) != outcomeTransportError {
					t.Fatalf("a body truncated to %d of %d bytes must be a *TransportError", length, len(trimmed))
				}
			}
		})
	}
}

func TestMissingFieldsAreReportedTogether(t *testing.T) {
	client := newStubClient(t, http.StatusOK, []byte(`{"status":"success","data":{"email":null}}`))
	_, err := client.User.GetInfo(context.Background())
	var transport *TransportError
	if !errors.As(err, &transport) {
		t.Fatalf("want a *TransportError, got %v", err)
	}
	for _, name := range []string{"name", "credit_left", "account_status"} {
		if !strings.Contains(transport.Message, name) {
			t.Errorf("message %q should name %q", transport.Message, name)
		}
	}

	client = newStubClient(t, http.StatusOK, []byte(`{"status":"success","data":{"receptors":[{"message_id":"m","status":1000,"receptor":"r"},{"status":1000}]}}`))
	_, err = client.SMS.GetStatus(context.Background(), &GetSmsStatusRequest{MessageIDs: []string{"m"}})
	if !errors.As(err, &transport) || !strings.Contains(transport.Message, "receptors[1].message_id") || !strings.Contains(transport.Message, "receptors[1].receptor") {
		t.Fatalf("want item fields named with their index, got %v", err)
	}
}

func TestSuccessStatusErrorWithoutErrorObjectIsTransportError(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"no error object", `{"status":"error"}`},
		{"null error object", `{"status":"error","error":null}`},
		{"error object without code", `{"status":"error","error":{"name":"X"}}`},
		{"error object without name", `{"status":"error","error":{"code":2005}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newStubClient(t, http.StatusOK, []byte(tc.body)).User.GetInfo(context.Background())
			var transport *TransportError
			if !errors.As(err, &transport) {
				t.Fatalf("want a *TransportError, got %v", err)
			}
		})
	}

	_, err := newStubClient(t, http.StatusOK, []byte(`{"status":"error","error":{"code":2005,"name":"INVALID_API_KEY"}}`)).User.GetInfo(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != WebServiceResponseCodeInvalidAPIKey {
		t.Fatalf("a full error envelope on a 2xx must be an *APIError, got %v", err)
	}
}

func TestMoneyRejectsQuotedNumber(t *testing.T) {
	body := `{"status":"success","data":{"name":"n","credit_left":"12.5","account_status":"active"}}`
	_, err := newStubClient(t, http.StatusOK, []byte(body)).User.GetInfo(context.Background())
	var transport *TransportError
	if !errors.As(err, &transport) {
		t.Fatalf("want a *TransportError, got %v", err)
	}
}

func TestStatusAndCancelShareOneIDPath(t *testing.T) {
	ids := []string{"a", "a", "b"}
	for _, test := range []struct {
		name string
		call func(*Client) error
		want []string
	}{
		{"sms status dedupes", func(c *Client) error {
			_, err := c.SMS.GetStatus(context.Background(), &GetSmsStatusRequest{MessageIDs: ids})
			return err
		}, []string{"a", "b"}},
		{"sms cancel keeps the body", func(c *Client) error {
			_, err := c.SMS.Cancel(context.Background(), &CancelSmsRequest{MessageIDs: ids})
			return err
		}, ids},
	} {
		t.Run(test.name, func(t *testing.T) {
			var seen []byte
			client := newStubClient(t, http.StatusOK, nil)
			client.httpClient.Transport = recordingBodyTripper{seen: &seen}
			_ = test.call(client)
			var body GetSmsStatusRequest
			if err := json.Unmarshal(seen, &body); err != nil || !reflect.DeepEqual(body.MessageIDs, test.want) {
				t.Fatalf("sent %s (%v), want ids %v", seen, err, test.want)
			}
		})
	}
}

type recordingBodyTripper struct{ seen *[]byte }

func (rt recordingBodyTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		*rt.seen, _ = io.ReadAll(req.Body)
	}
	return bodyRoundTripper{status: http.StatusInternalServerError}.RoundTrip(req)
}
