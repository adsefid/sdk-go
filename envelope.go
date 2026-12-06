package adsefid

import "encoding/json"

// errorEnvelope is the outer shape of every failed API response:
// {"status":"error","error":{"code":...,"name":"...","details":{...}}}.
type errorEnvelope struct {
	Status string        `json:"status"`
	Error  *errorPayload `json:"error"`
}

// errorPayload is the inner "error" object of errorEnvelope. Details stays
// raw so a malformed value cannot hide the error code.
type errorPayload struct {
	Code    *int            `json:"code"`
	Name    *string         `json:"name"`
	Details json.RawMessage `json:"details"`
}
