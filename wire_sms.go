package adsefid

import "time"

type sendSingleSmsWire struct {
	GroupID      *string                  `json:"group_id"`
	LocalID      *string                  `json:"local_id"`
	Status       *WebServiceMessageStatus `json:"status"`
	LineNumber   *string                  `json:"line_number"`
	LineSelector *LineSelector            `json:"line_selector"`
	Cost         *wireDecimal             `json:"cost"`
	Receptor     *string                  `json:"receptor"`
	SendTime     *time.Time               `json:"send_time"`
	MessageID    *string                  `json:"message_id"`
	SegmentCount *int                     `json:"segment_count"`
	Hide         *bool                    `json:"hide"`
}

func (w *sendSingleSmsWire) build() (*SendSingleSmsResponse, error) {
	p := newPresence()
	r := &SendSingleSmsResponse{
		GroupID:      need(p, "group_id", w.GroupID),
		LocalID:      w.LocalID,
		Status:       need(p, "status", w.Status),
		LineNumber:   need(p, "line_number", w.LineNumber),
		LineSelector: opt(w.LineSelector),
		Cost:         need(p, "cost", w.Cost.number()),
		Receptor:     need(p, "receptor", w.Receptor),
		SendTime:     w.SendTime,
		MessageID:    need(p, "message_id", w.MessageID),
		SegmentCount: need(p, "segment_count", w.SegmentCount),
		Hide:         need(p, "hide", w.Hide),
	}
	return r, p.err()
}

type bulkSmsReceptorResultWire struct {
	MessageID *string      `json:"message_id"`
	Receptor  *string      `json:"receptor"`
	LocalID   *string      `json:"local_id"`
	Status    *int         `json:"status"`
	Hide      *bool        `json:"hide"`
	Cost      *wireDecimal `json:"cost"`
}

func (w *bulkSmsReceptorResultWire) build(p *presence) BulkSmsReceptorResult {
	return BulkSmsReceptorResult{
		MessageID: w.MessageID,
		Receptor:  need(p, "receptor", w.Receptor),
		LocalID:   w.LocalID,
		Status:    need(p, "status", w.Status),
		Hide:      need(p, "hide", w.Hide),
		Cost:      need(p, "cost", w.Cost.number()),
	}
}

type sendBulkSmsWire struct {
	GroupID      *string                      `json:"group_id"`
	Receptors    *[]bulkSmsReceptorResultWire `json:"receptors"`
	Message      *string                      `json:"message"`
	SegmentCount *int                         `json:"segment_count"`
	SendTime     *time.Time                   `json:"send_time"`
	LineNumber   *string                      `json:"line_number"`
	LineSelector *LineSelector                `json:"line_selector"`
	Counts       *map[string]*int             `json:"counts"`
	TotalCount   *int                         `json:"total_count"`
	TotalCost    *wireDecimal                 `json:"total_cost"`
}

func (w *sendBulkSmsWire) build() (*SendBulkSmsResponse, error) {
	p := newPresence()
	r := &SendBulkSmsResponse{
		GroupID:      need(p, "group_id", w.GroupID),
		Receptors:    needList(p, "receptors", w.Receptors, (*bulkSmsReceptorResultWire).build),
		Message:      need(p, "message", w.Message),
		SegmentCount: need(p, "segment_count", w.SegmentCount),
		SendTime:     w.SendTime,
		LineNumber:   need(p, "line_number", w.LineNumber),
		LineSelector: opt(w.LineSelector),
		Counts:       needMap(p, "counts", w.Counts),
		TotalCount:   need(p, "total_count", w.TotalCount),
		TotalCost:    need(p, "total_cost", w.TotalCost.number()),
	}
	return r, p.err()
}

type p2pSmsMessageResultWire struct {
	MessageID    *string      `json:"message_id"`
	Receptor     *string      `json:"receptor"`
	Status       *int         `json:"status"`
	LocalID      *string      `json:"local_id"`
	Message      *string      `json:"message"`
	Hide         *bool        `json:"hide"`
	SegmentCount *int         `json:"segment_count"`
	Cost         *wireDecimal `json:"cost"`
}

func (w *p2pSmsMessageResultWire) build(p *presence) P2PSmsMessageResult {
	return P2PSmsMessageResult{
		MessageID:    w.MessageID,
		Receptor:     need(p, "receptor", w.Receptor),
		Status:       need(p, "status", w.Status),
		LocalID:      w.LocalID,
		Message:      need(p, "message", w.Message),
		Hide:         need(p, "hide", w.Hide),
		SegmentCount: need(p, "segment_count", w.SegmentCount),
		Cost:         need(p, "cost", w.Cost.number()),
	}
}

type sendP2PSmsWire struct {
	GroupID      *string                    `json:"group_id"`
	Messages     *[]p2pSmsMessageResultWire `json:"messages"`
	SendTime     *time.Time                 `json:"send_time"`
	LineNumber   *string                    `json:"line_number"`
	LineSelector *LineSelector              `json:"line_selector"`
	TotalCost    *wireDecimal               `json:"total_cost"`
	Counts       *map[string]*int           `json:"counts"`
}

func (w *sendP2PSmsWire) build() (*SendP2PSmsResponse, error) {
	p := newPresence()
	r := &SendP2PSmsResponse{
		GroupID:      need(p, "group_id", w.GroupID),
		Messages:     needList(p, "messages", w.Messages, (*p2pSmsMessageResultWire).build),
		SendTime:     w.SendTime,
		LineNumber:   need(p, "line_number", w.LineNumber),
		LineSelector: opt(w.LineSelector),
		TotalCost:    need(p, "total_cost", w.TotalCost.number()),
		Counts:       needMap(p, "counts", w.Counts),
	}
	return r, p.err()
}

type sendTemplateSmsWire struct {
	GroupID      *string                            `json:"group_id"`
	MessageID    *string                            `json:"message_id"`
	Status       *WebServiceMessageStatus           `json:"status"`
	LocalID      *string                            `json:"local_id"`
	LineNumber   *string                            `json:"line_number"`
	TemplateID   *string                            `json:"template_id"`
	SendTime     *time.Time                         `json:"send_time"`
	ExpiryDate   *time.Time                         `json:"expiry_date"`
	LineSelector *LineSelector                      `json:"line_selector"`
	Cost         *wireDecimal                       `json:"cost"`
	Receptor     *string                            `json:"receptor"`
	Message      *string                            `json:"message"`
	SegmentCount *int                               `json:"segment_count"`
	Parameters   *map[string]TemplateParameterValue `json:"parameters"`
}

func (w *sendTemplateSmsWire) build() (*SendTemplateSmsResponse, error) {
	p := newPresence()
	r := &SendTemplateSmsResponse{
		GroupID:      need(p, "group_id", w.GroupID),
		MessageID:    need(p, "message_id", w.MessageID),
		Status:       need(p, "status", w.Status),
		LocalID:      w.LocalID,
		LineNumber:   need(p, "line_number", w.LineNumber),
		TemplateID:   need(p, "template_id", w.TemplateID),
		SendTime:     w.SendTime,
		ExpiryDate:   w.ExpiryDate,
		LineSelector: opt(w.LineSelector),
		Cost:         need(p, "cost", w.Cost.number()),
		Receptor:     need(p, "receptor", w.Receptor),
		Message:      need(p, "message", w.Message),
		SegmentCount: need(p, "segment_count", w.SegmentCount),
		Parameters:   need(p, "parameters", w.Parameters),
	}
	return r, p.err()
}

type statusItemWire struct {
	MessageID    *string                  `json:"message_id"`
	LocalID      *string                  `json:"local_id"`
	Status       *WebServiceMessageStatus `json:"status"`
	Receptor     *string                  `json:"receptor"`
	SendTime     *time.Time               `json:"send_time"`
	DeliveryTime *time.Time               `json:"delivery_time"`
}

func (w *statusItemWire) build(p *presence) SmsStatusItem {
	return SmsStatusItem{
		MessageID:    need(p, "message_id", w.MessageID),
		LocalID:      w.LocalID,
		Status:       need(p, "status", w.Status),
		Receptor:     need(p, "receptor", w.Receptor),
		SendTime:     w.SendTime,
		DeliveryTime: w.DeliveryTime,
	}
}

type getSmsStatusWire struct {
	Receptors *[]statusItemWire `json:"receptors"`
}

func (w *getSmsStatusWire) build() (*GetSmsStatusResponse, error) {
	p := newPresence()
	r := &GetSmsStatusResponse{
		Receptors: needList(p, "receptors", w.Receptors, (*statusItemWire).build),
	}
	return r, p.err()
}

type cancelledItemWire struct {
	MessageID nullableString `json:"message_id"`
	LocalID   *string        `json:"local_id"`
	Status    *int           `json:"status"`
}

func (w *cancelledItemWire) build(p *presence) CancelledSmsItem {
	return CancelledSmsItem{
		MessageID: needNullable(p, "message_id", w.MessageID),
		LocalID:   w.LocalID,
		Status:    need(p, "status", w.Status),
	}
}

type cancelWire struct {
	CancelledMessages *[]cancelledItemWire `json:"cancelled_messages"`
	FailedToCancel    *[]cancelledItemWire `json:"failed_to_cancel"`
}

type cancelSmsWire struct{ cancelWire }

func (w *cancelSmsWire) build() (*CancelSmsResponse, error) {
	p := newPresence()
	build := (*cancelledItemWire).build
	r := &CancelSmsResponse{
		CancelledMessages: needList(p, "cancelled_messages", w.CancelledMessages, build),
		FailedToCancel:    needList(p, "failed_to_cancel", w.FailedToCancel, build),
	}
	return r, p.err()
}

type receivedSmsMessageWire struct {
	Message     *string    `json:"message"`
	LineNumber  *string    `json:"line_number"`
	ReceiveDate *time.Time `json:"receive_date"`
	Sender      *string    `json:"sender"`
}

func (w *receivedSmsMessageWire) build(p *presence) ReceivedSmsMessage {
	return ReceivedSmsMessage{
		Message:     need(p, "message", w.Message),
		LineNumber:  need(p, "line_number", w.LineNumber),
		ReceiveDate: need(p, "receive_date", w.ReceiveDate),
		Sender:      need(p, "sender", w.Sender),
	}
}

type getReceivedSmsWire struct {
	Messages *[]receivedSmsMessageWire `json:"messages"`
}

func (w *getReceivedSmsWire) build() (*GetReceivedSmsResponse, error) {
	p := newPresence()
	r := &GetReceivedSmsResponse{
		Messages: needList(p, "messages", w.Messages, (*receivedSmsMessageWire).build),
	}
	return r, p.err()
}
