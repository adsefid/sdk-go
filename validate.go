package adsefid

import (
	"encoding/json"
	"mime"
	"regexp"
	"strings"
)

// localIDPattern matches a valid local_id: 1-36 ASCII letters/digits, with
// '-', '_', '.', ':' allowed only strictly between the first and last
// character.
var localIDPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9\-_.:]{0,34}[A-Za-z0-9])?$`)

const (
	maxSmsMessageLength       = 900
	maxMessengerMessageLength = 4000
	maxCombinedIDsLookup      = 2000
	maxCombinedIDsCancel      = 2000
	minReceivedCount          = 1
	maxReceivedCount          = 499
	minTemplatesTake          = 1
	maxTemplatesTake          = 100
)

// validateLocalID mirrors the service, which normalizes a blank local_id to
// "not supplied" before validating it. A nil, empty or whitespace-only value is
// therefore accepted and simply omitted from the request.
func validateLocalID(localID *string, field string) *ValidationError {
	if localID == nil || strings.TrimSpace(*localID) == "" {
		return nil
	}
	if !localIDPattern.MatchString(*localID) {
		return &ValidationError{
			Field:   field,
			Message: "must be 1-36 ASCII letters/digits, with '-', '_', '.', ':' allowed only between the first and last character",
		}
	}
	return nil
}

func requireNonEmpty(value, field string) *ValidationError {
	if value == "" {
		return &ValidationError{Field: field, Message: "is required"}
	}
	return nil
}

func requireRequest[T any](value *T) *ValidationError {
	if value == nil {
		return &ValidationError{Field: "request", Message: "is required"}
	}
	return nil
}

// requireMaxLength counts UTF-16 code units, not runes or bytes, because that
// is what the server counts. A character outside the Basic Multilingual Plane
// (an emoji, say) is one rune but two UTF-16 code units, so counting runes here
// would accept a message the server rejects.
func requireMaxLength(value string, maxLength int, field string) *ValidationError {
	if utf16Length(value) > maxLength {
		return &ValidationError{Field: field, Message: "exceeds the maximum allowed length"}
	}
	return nil
}

func utf16Length(value string) int {
	length := 0
	for _, r := range value {
		if r > 0xFFFF {
			length += 2
		} else {
			length++
		}
	}
	return length
}

func requireNonEmptySlice[T any](values []T, field string) *ValidationError {
	if len(values) == 0 {
		return &ValidationError{Field: field, Message: "must contain at least one item"}
	}
	return nil
}

func requireInRange(value, minValue, maxValue int, field string) *ValidationError {
	if value < minValue || value > maxValue {
		return &ValidationError{Field: field, Message: "is out of the allowed range"}
	}
	return nil
}

func requireAtLeastOne(firstProvided, secondProvided bool, message string) *ValidationError {
	if !firstProvided && !secondProvided {
		return &ValidationError{Message: message}
	}
	return nil
}

func requireCombinedCountAtMost(count1, count2, maxAllowed int, message string) *ValidationError {
	if count1+count2 > maxAllowed {
		return &ValidationError{Message: message}
	}
	return nil
}

// lookupIDs enforces the shared rules of the get-status endpoints: at least
// one id list, and at most maxCombinedIDsLookup distinct ids in total. It
// returns the deduplicated lists to send.
func lookupIDs(messageIDs, localIDs []string) ([]string, []string, *ValidationError) {
	if err := requireAtLeastOne(len(messageIDs) > 0, len(localIDs) > 0, "at least one of MessageIDs or LocalIDs is required"); err != nil {
		return nil, nil, err
	}
	messageIDs, localIDs = uniqueIDs(messageIDs), uniqueIDs(localIDs)
	if err := requireCombinedCountAtMost(len(messageIDs), len(localIDs), maxCombinedIDsLookup, "the combined distinct count of MessageIDs and LocalIDs must not exceed 2000"); err != nil {
		return nil, nil, err
	}
	return messageIDs, localIDs, nil
}

func distinctCount(values []string) int {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		seen[value] = struct{}{}
	}
	return len(seen)
}

// validateTemplateParameters rejects a number parameter with no JSON
// representation (NaN or an infinity from NumberParam), which would otherwise
// surface as a confusing encoding failure.
func validateTemplateParameters(parameters map[string]TemplateParameterValue, field string) *ValidationError {
	for name, value := range parameters {
		if !value.isNumber {
			continue
		}
		if !json.Valid([]byte(value.numberValue)) {
			return &ValidationError{Field: field, Message: "parameter " + name + " must be a finite number"}
		}
	}
	return nil
}

func validateUploadHeaders(fileName, contentType string) *ValidationError {
	if strings.ContainsAny(fileName, "\r\n\x00") {
		return &ValidationError{Field: "fileName", Message: "must not contain CR, LF or NUL"}
	}
	if _, _, err := mime.ParseMediaType(contentType); err != nil || strings.ContainsAny(contentType, "\r\n\x00") {
		return &ValidationError{Field: "contentType", Message: "must be a valid media type with no CR, LF or NUL"}
	}
	return nil
}
