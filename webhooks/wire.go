package webhooks

import (
	"fmt"
	"strings"
	"time"

	adsefid "github.com/adsefid/sdk-go"
)

// A delivery body is decoded in two steps: first only its type, then the whole
// body into that event's wire struct, whose required fields are pointers so a
// field the sender left out is told apart from a zero value.

type typeWire struct {
	Type string `json:"type"`
}

type metaWire struct {
	ID         *string    `json:"id"`
	Type       *string    `json:"type"`
	OccurredAt *time.Time `json:"occurred_at"`
	Attempt    *int       `json:"attempt"`
	Version    *string    `json:"version"`
}

func (w *metaWire) build(missing *[]string) eventMeta {
	return eventMeta{
		id:         need(missing, "id", w.ID),
		eventType:  EventType(need(missing, "type", w.Type)),
		occurredAt: need(missing, "occurred_at", w.OccurredAt),
		attempt:    need(missing, "attempt", w.Attempt),
		version:    need(missing, "version", w.Version),
	}
}

type receivedMessageWire struct {
	ID          *int64     `json:"id"`
	LineNumber  *string    `json:"line_number"`
	Sender      *string    `json:"sender"`
	Message     *string    `json:"message"`
	ReceiveDate *time.Time `json:"receive_date"`
}

func (w *receivedMessageWire) build(missing *[]string) ReceivedMessageItem {
	return ReceivedMessageItem{
		ID:          need(missing, "id", w.ID),
		LineNumber:  need(missing, "line_number", w.LineNumber),
		Sender:      need(missing, "sender", w.Sender),
		Message:     need(missing, "message", w.Message),
		ReceiveDate: need(missing, "receive_date", w.ReceiveDate),
	}
}

type statusUpdateWire struct {
	ID             *string                          `json:"id"`
	LocalID        *string                          `json:"local_id"`
	StatusDelivery *adsefid.WebServiceMessageStatus `json:"status_delivery"`
	DeliveryTime   *time.Time                       `json:"delivery_time"`
}

func (w *statusUpdateWire) build(missing *[]string) StatusUpdateItem {
	return StatusUpdateItem{
		ID:             need(missing, "id", w.ID),
		LocalID:        w.LocalID,
		StatusDelivery: need(missing, "status_delivery", w.StatusDelivery),
		DeliveryTime:   w.DeliveryTime,
	}
}

// eventWire is the wire shape of a whole delivery whose data is a list of W.
type eventWire[W any] struct {
	metaWire
	Data *[]W `json:"data"`
}

func buildEvent[W, T any](w *eventWire[W], build func(*W, *[]string) T) (eventMeta, []T, []string) {
	var missing []string
	meta := w.build(&missing)
	return meta, needList(&missing, "data", w.Data, build), missing
}

func need[T any](missing *[]string, name string, v *T) T {
	if v == nil {
		*missing = append(*missing, name)
		var zero T
		return zero
	}
	return *v
}

func needList[W, T any](missing *[]string, name string, items *[]W, build func(*W, *[]string) T) []T {
	if items == nil {
		*missing = append(*missing, name)
		return nil
	}
	built := make([]T, len(*items))
	for i := range *items {
		var itemMissing []string
		built[i] = build(&(*items)[i], &itemMissing)
		for _, field := range itemMissing {
			*missing = append(*missing, fmt.Sprintf("%s[%d].%s", name, i, field))
		}
	}
	return built
}

func missingError(event string, missing []string) error {
	return &adsefid.WebhookVerificationError{Message: "webhook " + event + " payload is missing required fields: " + strings.Join(missing, ", ")}
}
