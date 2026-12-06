package adsefid

import (
	"encoding/json"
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
	maxCombinedIDs            = 2000
	minReceivedCount          = 1
	maxReceivedCount          = 499
	minTemplatesTake          = 1
	maxTemplatesTake          = 100

	headerForbiddenChars = "\r\n\x00"
)

// validateLocalID mirrors the service, which normalizes a blank local_id to
// "not supplied" before validating it. A nil, empty or whitespace-only value is
// therefore accepted and sent unchanged; the service then treats it as absent.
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

// idLookup is the single path for every request that identifies messages by id
// lists (status lookups and cancellations). It drops duplicate ids once, then
// enforces the shared rules on the deduplicated lists: at least one id, and at
// most maxCombinedIDs distinct ids across both lists. It returns the lists to
// send; a cancellation only validates with it and sends its request unchanged.
func idLookup(messageIDs, localIDs []string) ([]string, []string, *ValidationError) {
	messageIDs, localIDs = uniqueIDs(messageIDs), uniqueIDs(localIDs)
	if len(messageIDs)+len(localIDs) == 0 {
		return nil, nil, &ValidationError{Message: "at least one of MessageIDs or LocalIDs is required"}
	}
	if len(messageIDs)+len(localIDs) > maxCombinedIDs {
		return nil, nil, &ValidationError{Message: "the combined distinct count of MessageIDs and LocalIDs must not exceed 2000"}
	}
	return messageIDs, localIDs, nil
}

func uniqueIDs(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	ids := make([]string, 0, len(values))
	for _, value := range values {
		if _, dup := seen[value]; !dup {
			seen[value] = struct{}{}
			ids = append(ids, value)
		}
	}
	return ids
}

// requireNoControlChars rejects the characters that would let a value break
// out of the multipart header it is written into.
func requireNoControlChars(value, field string) *ValidationError {
	if strings.ContainsAny(value, headerForbiddenChars) {
		return &ValidationError{Field: field, Message: "must not contain CR, LF or NUL characters"}
	}
	return nil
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
