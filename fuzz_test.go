package adsefid

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// seedFiles returns the golden fixtures under dir, read from testdata so the
// seeds are never copied into the repository.
func seedFiles(tb testing.TB, dir string) [][]byte {
	tb.Helper()
	paths, err := filepath.Glob(filepath.Join("testdata", dir, "*"))
	if err != nil || len(paths) == 0 {
		tb.Fatalf("no seeds in testdata/%s: %v", dir, err)
	}
	seeds := make([][]byte, 0, len(paths))
	for _, path := range paths {
		body, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		seeds = append(seeds, body)
	}
	return seeds
}

// FuzzDecodeResponse feeds arbitrary bodies and statuses through every
// endpoint. The result is always a decoded response or one of the SDK's typed
// errors, and a success never comes from a body that is not a success envelope.
func FuzzDecodeResponse(f *testing.F) {
	for i, body := range append(seedFiles(f, "envelopes"), seedFiles(f, "errors")...) {
		f.Add(uint8(i), http.StatusOK, body)
		f.Add(uint8(i), http.StatusBadRequest, body)
	}
	f.Add(uint8(0), http.StatusTooManyRequests, []byte(""))

	f.Fuzz(func(t *testing.T, endpoint uint8, status int, body []byte) {
		if status < 100 || status > 599 {
			t.Skip()
		}
		call := endpointCalls[int(endpoint)%len(endpointCalls)].call
		err := call(context.Background(), newStubClient(t, status, body))
		if err == nil {
			var envelope struct {
				Status string `json:"status"`
			}
			if status < 200 || status > 299 || json.Unmarshal(body, &envelope) != nil || envelope.Status != statusSuccess {
				t.Fatalf("succeeded on status %d with body %q", status, body)
			}
			return
		}
		var (
			transport *TransportError
			apiErr    *APIError
		)
		if !errors.As(err, &transport) && !errors.As(err, &apiErr) {
			t.Fatalf("untyped error %T: %v", err, err)
		}
	})
}

// FuzzParseTime feeds arbitrary strings through the timestamp field of a
// response. A timestamp that decodes must be valid RFC 3339.
func FuzzParseTime(f *testing.F) {
	for _, body := range seedFiles(f, "envelopes") {
		var seen map[string]any
		_ = json.Unmarshal(body, &seen)
		collectTimestamps(seen, func(value string) { f.Add(value) })
	}
	f.Add("2026-09-19T11:43:10.4030292+03:30")
	f.Add("2026-09-19T11:43:10Z")
	f.Add("")
	f.Add(junkDate)

	f.Fuzz(func(t *testing.T, value string) {
		quoted, err := json.Marshal(value)
		if err != nil {
			t.Skip()
		}
		body := `{"status":"success","data":{"messages":[{"message":"m","line_number":"l","receive_date":` + string(quoted) + `,"sender":"s"}]}}`
		client := newStubClient(t, http.StatusOK, []byte(body))
		response, err := client.SMS.GetReceived(context.Background(), &GetReceivedSmsRequest{LineNumber: "l"})
		if err != nil {
			var transport *TransportError
			if !errors.As(err, &transport) {
				t.Fatalf("untyped error %T: %v", err, err)
			}
			return
		}
		if _, err := time.Parse(time.RFC3339Nano, response.Messages[0].ReceiveDate.Format(time.RFC3339Nano)); err != nil {
			t.Fatalf("decoded %q to an unrepresentable time: %v", value, err)
		}
	})
}

func collectTimestamps(node any, add func(string)) {
	switch typed := node.(type) {
	case string:
		if _, err := time.Parse(time.RFC3339Nano, typed); err == nil && strings.Contains(typed, "T") {
			add(typed)
		}
	case map[string]any:
		for _, child := range typed {
			collectTimestamps(child, add)
		}
	case []any:
		for _, child := range typed {
			collectTimestamps(child, add)
		}
	}
}
