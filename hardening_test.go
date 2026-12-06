package adsefid

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNewClientRejectsLineBreakInAPIKey(t *testing.T) {
	for _, key := range []string{"key\r\nX-Evil: 1", "key\n", "\rkey"} {
		_, err := NewClient(key)
		var validation *ValidationError
		if !errors.As(err, &validation) || validation.Field != "apiKey" {
			t.Errorf("NewClient(%q) = %v, want an apiKey *ValidationError", key, err)
		}
	}
}

func TestUploadFileRejectsUnsafePartHeaders(t *testing.T) {
	for _, tc := range []struct {
		name, fileName, contentType, field string
	}{
		{"CRLF in file name", "a.png\r\nX-Evil: 1", "image/png", "fileName"},
		{"LF in file name", "a\n.png", "image/png", "fileName"},
		{"NUL in file name", "a\x00.png", "image/png", "fileName"},
		{"content type is not a media type", "a.png", "not a media type", "contentType"},
		{"CRLF in content type", "a.png", "image/png\r\nX-Evil: 1", "contentType"},
		{"NUL in content type", "a.png", "image/png\x00", "contentType"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newFixtureClient(t, "envelopes/messenger.upload_file.success.json")
			_, err := client.Messenger.UploadFile(context.Background(), strings.NewReader("x"), tc.fileName, tc.contentType)
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Field != tc.field || len(*requests) != 0 {
				t.Fatalf("got %v with %d requests, want a %s *ValidationError and no request", err, len(*requests), tc.field)
			}
		})
	}
}

func TestStatusLookupSendsDeduplicatedIDs(t *testing.T) {
	client, requests := newFixtureClient(t, "envelopes/sms.get_status.success.json")
	if _, err := client.SMS.GetStatus(context.Background(), &GetSmsStatusRequest{MessageIDs: []string{"a", "b", "a"}, LocalIDs: []string{"x", "x"}}); err != nil {
		t.Fatal(err)
	}
	var body GetSmsStatusRequest
	if err := json.Unmarshal(onlyRequest(t, requests).Body, &body); err != nil {
		t.Fatal(err)
	}
	if strings.Join(body.MessageIDs, ",") != "a,b" || strings.Join(body.LocalIDs, ",") != "x" {
		t.Errorf("body = %+v", body)
	}
}

func TestErrorEnvelopeParity(t *testing.T) {
	const success = `{"status":"success","data":{"file_id":"f"}}`
	for _, tc := range []struct {
		name     string
		status   int
		body     string
		wantType string
		wantCode WebServiceResponseCode
		details  bool
	}{
		{"2xx error without error object", 200, `{"status":"error"}`, "transport", 0, false},
		{"2xx error with non-integer code", 200, `{"status":"error","error":{"code":"x","name":"N"}}`, "transport", 0, false},
		{"2xx error with usable object", 200, `{"status":"error","error":{"code":2014,"name":"INVALID_RECEPTOR"}}`, "api", 2014, false},
		{"2xx unknown status", 200, `{"status":"ok","data":{"file_id":"f"}}`, "transport", 0, false},
		{"4xx without envelope", 400, `oops`, "api", WebServiceResponseCode(-1), false},
		{"4xx success status with error object", 400, `{"status":"success","error":{"code":2014,"name":"N"}}`, "api", WebServiceResponseCode(-1), false},
		{"4xx error missing name", 400, `{"status":"error","error":{"code":2014}}`, "api", WebServiceResponseCode(-1), false},
		{"4xx error missing code", 400, `{"status":"error","error":{"name":"N"}}`, "api", WebServiceResponseCode(-1), false},
		{"4xx fractional code", 400, `{"status":"error","error":{"code":1.5,"name":"N"}}`, "api", WebServiceResponseCode(-1), false},
		{"bare 429", 429, ``, "rate", WebServiceResponseCodeRequestLimitReached, false},
		{"429 with envelope", 429, `{"status":"error","error":{"code":2014,"name":"N"}}`, "rate", 2014, false},
		{"2035 on 400", 400, `{"status":"error","error":{"code":2035,"name":"MESSAGE_LIMIT"}}`, "rate", WebServiceResponseCodeMessageLimitReached, false},
		{"malformed details keep the code", 400, `{"status":"error","error":{"code":2014,"name":"N","details":"nope"}}`, "api", 2014, false},
		{"malformed item details keep the code", 400, `{"status":"error","error":{"code":2014,"name":"N","details":{"items":[{"index":"x"}]}}}`, "api", 2014, false},
		{"valid details", 400, `{"status":"error","error":{"code":2014,"name":"N","details":{"errors":{"receptor":{"code":2014,"name":"N"}}}}}`, "api", 2014, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newTestClient(t, jsonHandler(tc.status, []byte(tc.body)))
			_, err := client.Messenger.UploadFile(context.Background(), strings.NewReader("x"), "a.png", "image/png")
			var transport *TransportError
			var apiErr *APIError
			var rate *RateLimitError
			switch tc.wantType {
			case "transport":
				if !errors.As(err, &transport) || errors.As(err, &apiErr) {
					t.Fatalf("want *TransportError, got %#v", err)
				}
				return
			case "rate":
				if !errors.As(err, &rate) {
					t.Fatalf("want *RateLimitError, got %#v", err)
				}
			default:
				if errors.As(err, &rate) || !errors.As(err, &apiErr) {
					t.Fatalf("want a plain *APIError, got %#v", err)
				}
			}
			errors.As(err, &apiErr)
			if apiErr.Code != tc.wantCode {
				t.Errorf("code = %d, want %d", apiErr.Code, tc.wantCode)
			}
			if (apiErr.Details != nil) != tc.details {
				t.Errorf("details = %+v, want present=%v", apiErr.Details, tc.details)
			}
			if tc.wantCode == -1 && apiErr.Name != "UNKNOWN_ERROR" {
				t.Errorf("name = %q", apiErr.Name)
			}
		})
	}
	client, _ := newTestClient(t, jsonHandler(200, []byte(success)))
	if _, err := client.Messenger.UploadFile(context.Background(), strings.NewReader("x"), "a.png", "image/png"); err != nil {
		t.Fatalf("a well-formed success must still pass: %v", err)
	}
}

func TestCancelAndTimeoutHaveDistinctMessages(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()

	for _, tc := range []struct {
		name    string
		ctx     context.Context
		target  error
		message string
	}{
		{"canceled", canceled, context.Canceled, "request canceled"},
		{"deadline", expired, context.DeadlineExceeded, "request timed out"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newFixtureClient(t, "envelopes/user.get_info.success.json")
			_, err := client.User.GetInfo(tc.ctx)
			var transport *TransportError
			if !errors.As(err, &transport) || transport.Message != tc.message || !errors.Is(err, tc.target) {
				t.Fatalf("got %#v, want message %q wrapping %v", err, tc.message, tc.target)
			}
		})
	}

	slow, _ := newTestClient(t, func(http.ResponseWriter, *http.Request) { time.Sleep(200 * time.Millisecond) })
	slow.httpClient.Timeout = 20 * time.Millisecond
	_, err := slow.User.GetInfo(context.Background())
	var transport *TransportError
	if !errors.As(err, &transport) || transport.Message != "request timed out" {
		t.Fatalf("http.Client timeout: got %#v", err)
	}
}

func TestMalformedSuccessBodyIsATransportError(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		fixture string
		call    func(*Client) error
		remove  []string
	}{
		{"sms.send_single.success", func(c *Client) error {
			_, err := c.SMS.SendSingle(ctx, &SendSingleSmsRequest{Receptor: "r", LineNumber: "l", Message: "m"})
			return err
		}, []string{"group_id", "message_id", "line_number", "cost", "receptor"}},
		{"sms.send_bulk.partial_success", func(c *Client) error {
			_, err := c.SMS.SendBulk(ctx, &SendBulkSmsRequest{Receptors: []BulkSmsReceptor{{Receptor: "r"}}, Message: "m", LineNumber: "l"})
			return err
		}, []string{"group_id", "receptors", "message", "line_number", "counts", "total_cost", "receptors.0.cost"}},
		{"sms.send_p2p.partial_success", func(c *Client) error {
			_, err := c.SMS.SendP2P(ctx, &SendP2PSmsRequest{Messages: []P2PSmsMessage{{Receptor: "r", Message: "m"}}, LineNumber: "l"})
			return err
		}, []string{"group_id", "messages", "line_number", "total_cost", "counts", "messages.0.cost"}},
		{"sms.send_template.success", func(c *Client) error {
			_, err := c.SMS.SendTemplate(ctx, &SendTemplateSmsRequest{TemplateID: "t", Receptor: "r", LineNumber: "l"})
			return err
		}, []string{"group_id", "message_id", "line_number", "template_id", "cost", "receptor", "message"}},
		{"sms.get_status.success", func(c *Client) error {
			_, err := c.SMS.GetStatus(ctx, &GetSmsStatusRequest{MessageIDs: []string{"a"}})
			return err
		}, []string{"receptors", "receptors.0.message_id", "receptors.0.receptor"}},
		{"sms.cancel.success", func(c *Client) error {
			_, err := c.SMS.Cancel(ctx, &CancelSmsRequest{MessageIDs: []string{"a"}})
			return err
		}, []string{"cancelled_messages", "failed_to_cancel"}},
		{"sms.get_received.success", func(c *Client) error {
			_, err := c.SMS.GetReceived(ctx, &GetReceivedSmsRequest{LineNumber: "l"})
			return err
		}, []string{"messages", "messages.0.line_number", "messages.0.receive_date", "messages.0.sender"}},
		{"messenger.send_single.success", func(c *Client) error {
			_, err := c.Messenger.SendSingle(ctx, &SendSingleMessengerRequest{Message: "m", Receptor: "r", Profile: "p"})
			return err
		}, []string{"group_id", "message_id", "receptor", "cost", "profile", "messenger"}},
		{"messenger.send_bulk.success", func(c *Client) error {
			_, err := c.Messenger.SendBulk(ctx, &SendBulkMessengerRequest{Receptors: []BulkMessengerReceptor{{Receptor: "r"}}, Message: "m", Profile: "p"})
			return err
		}, []string{"group_id", "receptors", "message", "total_cost", "counts", "profile", "messenger", "receptors.0.cost"}},
		{"messenger.send_p2p.success", func(c *Client) error {
			_, err := c.Messenger.SendP2P(ctx, &SendP2PMessengerRequest{Receptors: []P2PMessengerReceptor{{Receptor: "r", Message: "m"}}, Profile: "p"})
			return err
		}, []string{"group_id", "receptors", "total_cost", "counts", "profile", "messenger", "receptors.0.cost"}},
		{"messenger.send_template.success", func(c *Client) error {
			_, err := c.Messenger.SendTemplate(ctx, &SendTemplateMessengerRequest{TemplateID: "t", Receptor: "r", Profile: "p"})
			return err
		}, []string{"group_id", "message_id", "template_id", "cost", "receptor", "message", "profile", "messenger"}},
		{"messenger.upload_file.success", func(c *Client) error {
			_, err := c.Messenger.UploadFile(ctx, strings.NewReader("x"), "a.png", "image/png")
			return err
		}, []string{"file_id"}},
		{"messenger.get_status.success", func(c *Client) error {
			_, err := c.Messenger.GetStatus(ctx, &GetMessengerStatusRequest{MessageIDs: []string{"a"}})
			return err
		}, []string{"receptors", "receptors.0.message_id", "receptors.0.receptor"}},
		{"messenger.cancel.success", func(c *Client) error {
			_, err := c.Messenger.Cancel(ctx, &CancelMessengerRequest{MessageIDs: []string{"a"}})
			return err
		}, []string{"cancelled_messages", "failed_to_cancel"}},
		{"user.get_info.success", func(c *Client) error { _, err := c.User.GetInfo(ctx); return err },
			[]string{"name", "credit_left", "account_status"}},
		{"user.get_lines.success", func(c *Client) error { _, err := c.User.GetLines(ctx); return err },
			[]string{"0.line_number"}},
		{"user.get_profiles.success", func(c *Client) error { _, err := c.User.GetProfiles(ctx); return err },
			[]string{"0.id", "0.messenger"}},
		{"user.get_templates.success", func(c *Client) error { _, err := c.User.GetTemplates(ctx, nil); return err },
			[]string{"items", "items.0.template_id", "items.0.content", "items.0.parameters", "items.0.state", "items.0.created_at", "items.0.updated_at"}},
	} {
		for _, path := range tc.remove {
			t.Run(tc.fixture+"/"+path, func(t *testing.T) {
				var envelope map[string]any
				if err := json.Unmarshal(mustFixture(t, "envelopes/"+tc.fixture+".json"), &envelope); err != nil {
					t.Fatal(err)
				}
				envelope["data"] = removePath(envelope["data"], strings.Split(path, "."))
				body, err := json.Marshal(envelope)
				if err != nil {
					t.Fatal(err)
				}
				client, _ := newTestClient(t, jsonHandler(http.StatusOK, body))
				var transport *TransportError
				if err := tc.call(client); !errors.As(err, &transport) {
					t.Fatalf("want *TransportError, got %#v", err)
				}
			})
		}
	}
}

func removePath(node any, path []string) any {
	switch typed := node.(type) {
	case map[string]any:
		if len(path) == 1 {
			delete(typed, path[0])
		} else {
			typed[path[0]] = removePath(typed[path[0]], path[1:])
		}
	case []any:
		index, _ := strconv.Atoi(path[0])
		if len(path) == 1 {
			return append(typed[:index:index], typed[index+1:]...)
		}
		typed[index] = removePath(typed[index], path[1:])
	}
	return node
}
