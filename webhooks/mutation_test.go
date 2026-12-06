package webhooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	adsefid "github.com/adsefid/sdk-go"
)

var bodyFixtures = []string{
	"webhooks/receive.body.json",
	"webhooks/status.body.json",
	"webhooks/messenger_status.body.json",
}

// verifySigned verifies body under a fresh timestamp and a correct signature,
// so only the body's own content decides the result.
func verifySigned(t testing.TB, body []byte) (WebhookEvent, error) {
	t.Helper()
	vector, _ := loadVector(t)
	timestamp := nowTimestamp()
	return Verify(body, sign(t, vector.Secret, timestamp, body), timestamp, vector.Secret)
}

type wireNode struct {
	path     []any
	original any
}

func decodeJSON(t testing.TB, body []byte) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return root
}

func collectNodes(node any, prefix []any, out *[]wireNode) {
	switch typed := node.(type) {
	case map[string]any:
		for key, child := range typed {
			path := append(append([]any{}, prefix...), key)
			*out = append(*out, wireNode{path, child})
			collectNodes(child, path, out)
		}
	case []any:
		for i, child := range typed {
			path := append(append([]any{}, prefix...), i)
			*out = append(*out, wireNode{path, child})
			collectNodes(child, path, out)
		}
	}
}

func rewriteNode(node any, path []any, change func() (any, bool)) any {
	switch typed := node.(type) {
	case map[string]any:
		key := path[0].(string)
		if len(path) > 1 {
			typed[key] = rewriteNode(typed[key], path[1:], change)
		} else if value, remove := change(); remove {
			delete(typed, key)
		} else {
			typed[key] = value
		}
	case []any:
		index := path[0].(int)
		if len(path) > 1 {
			typed[index] = rewriteNode(typed[index], path[1:], change)
		} else if value, remove := change(); remove {
			return append(typed[:index:index], typed[index+1:]...)
		} else {
			typed[index] = value
		}
	}
	return node
}

const junkDate = "2026-13-45T99:99:99Z"

// TestDeliveryBodyMutations mutates every field of the golden delivery bodies,
// re-signs each variant, and checks the strict decoding: a missing required
// field, a wrong type or a bad timestamp is a *WebhookVerificationError, while
// a null or absent local_id or delivery_time still verifies.
func TestDeliveryBodyMutations(t *testing.T) {
	type mutation struct {
		name  string
		value any
		same  func(original any) bool
	}
	mutations := []mutation{
		{"null", nil, func(original any) bool { return original == nil }},
		{"string", "~junk~", func(original any) bool { _, ok := original.(string); return ok || original == nil }},
		{"number", json.Number("12345"), func(original any) bool { _, ok := original.(json.Number); return ok || original == nil }},
		{"bool", true, func(original any) bool { _, ok := original.(bool); return ok || original == nil }},
		{"empty array", []any{}, func(original any) bool { return original == nil }},
		{"empty object", map[string]any{}, func(original any) bool { return original == nil }},
	}
	nullable := map[string]bool{"local_id": true, "delivery_time": true}

	for _, fixture := range bodyFixtures {
		t.Run(fixture, func(t *testing.T) {
			original := mustFixture(t, fixture)
			if _, err := verifySigned(t, original); err != nil {
				t.Fatalf("the unmodified body must verify: %v", err)
			}
			var nodes []wireNode
			collectNodes(decodeJSON(t, original), nil, &nodes)

			check := func(label string, path []any, root any, wantSuccess bool) {
				body, err := json.Marshal(root)
				if err != nil {
					t.Fatal(err)
				}
				_, err = verifySigned(t, body)
				var verification *adsefid.WebhookVerificationError
				switch {
				case err == nil && !wantSuccess:
					t.Errorf("%s at %v: verified, want a rejection", label, path)
				case err != nil && wantSuccess:
					t.Errorf("%s at %v: %v, want it to verify", label, path, err)
				case err != nil && !errors.As(err, &verification):
					t.Errorf("%s at %v: untyped error %T", label, path, err)
				}
			}

			for _, node := range nodes {
				last := node.path[len(node.path)-1]
				key, _ := last.(string)
				_, isIndex := last.(int)

				root := decodeJSON(t, original)
				root = rewriteNode(root, node.path, func() (any, bool) { return nil, true })
				check("delete", node.path, root, len(node.path) > 1 && (isIndex || nullable[key]))

				if text, ok := node.original.(string); ok {
					if _, err := time.Parse(time.RFC3339Nano, text); err == nil {
						root = rewriteNode(decodeJSON(t, original), node.path, func() (any, bool) { return junkDate, false })
						check("junk date", node.path, root, false)
					}
				}

				for _, m := range mutations {
					if m.same(node.original) {
						continue
					}
					value := m.value
					root = rewriteNode(decodeJSON(t, original), node.path, func() (any, bool) { return value, false })
					wantSuccess := nullable[key] && m.name == "null"
					if _, isArray := node.original.([]any); isArray && m.name == "empty array" {
						wantSuccess = true
					}
					check(m.name, node.path, root, wantSuccess)
				}
			}

			trimmed := bytes.TrimRight(original, " \r\n\t")
			for length := 0; length < len(trimmed); length++ {
				if _, err := verifySigned(t, trimmed[:length]); err == nil {
					t.Fatalf("a body truncated to %d of %d bytes must be rejected", length, len(trimmed))
				}
			}
		})
	}
}

func TestMissingDeliveryFieldsAreReportedTogether(t *testing.T) {
	_, err := verifySigned(t, []byte(`{"type":"status","data":[{"local_id":null}]}`))
	var verification *adsefid.WebhookVerificationError
	if !errors.As(err, &verification) {
		t.Fatalf("want a *WebhookVerificationError, got %v", err)
	}
	for _, name := range []string{"id", "occurred_at", "attempt", "version", "data[0].id", "data[0].status_delivery"} {
		if !strings.Contains(verification.Message, name) {
			t.Errorf("message %q should name %q", verification.Message, fmt.Sprint(name))
		}
	}
}

// FuzzWebhookVerify feeds arbitrary bodies, signatures and timestamps to
// Verify. An empty signature is replaced by a valid one so the fuzzer also
// reaches the body parser. The result is an event or a
// *WebhookVerificationError, never a panic.
func FuzzWebhookVerify(f *testing.F) {
	vector, _ := loadVector(f)
	for _, name := range bodyFixtures {
		f.Add(mustFixture(f, name), "", "")
	}
	f.Add(mustFixture(f, "webhooks/unknown_type.body.json"), "", "")
	f.Add(mustFixture(f, vector.BodyFile), vector.Signature, vector.Timestamp)
	f.Add(mustFixture(f, vector.BodyFile), vector.TamperedSignature, vector.Timestamp)

	f.Fuzz(func(t *testing.T, body []byte, signature, timestamp string) {
		if timestamp == "" {
			timestamp = nowTimestamp()
		}
		if signature == "" {
			signature = sign(t, vector.Secret, timestamp, body)
		}
		event, err := Verify(body, signature, timestamp, vector.Secret)
		if err == nil {
			if event == nil || event.Type() == "" {
				t.Fatalf("verified without an event for body %q", body)
			}
			return
		}
		var verification *adsefid.WebhookVerificationError
		if !errors.As(err, &verification) {
			t.Fatalf("untyped error %T: %v", err, err)
		}
	})
}
