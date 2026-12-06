package adsefid

const (
	statusSuccess = "success"
	statusError   = "error"
)

// successEnvelope is the outer shape of every successful API response:
// {"status":"success","data":...}. W is the wire type of data.
type successEnvelope[W any] struct {
	Status string `json:"status"`
	Data   *W     `json:"data"`
}

// errorEnvelope is the outer shape of every failed API response:
// {"status":"error","error":{"code":...,"name":"...","details":{...}}}.
type errorEnvelope struct {
	Status string        `json:"status"`
	Error  *errorPayload `json:"error"`
}

// errorPayload is the inner "error" object of errorEnvelope. Code and Name are
// pointers because an error object without both is not a full error envelope.
type errorPayload struct {
	Code    *int             `json:"code"`
	Name    *string          `json:"name"`
	Details *APIErrorDetails `json:"details"`
}
