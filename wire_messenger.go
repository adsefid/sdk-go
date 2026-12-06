package adsefid

import "time"

type sendSingleMessengerWire struct {
	GroupID   *string                  `json:"group_id"`
	MessageID *string                  `json:"message_id"`
	Status    *WebServiceMessageStatus `json:"status"`
	Receptor  *string                  `json:"receptor"`
	LocalID   *string                  `json:"local_id"`
	Hide      *bool                    `json:"hide"`
	Cost      *wireDecimal             `json:"cost"`
	SendTime  *time.Time               `json:"send_time"`
	Profile   *string                  `json:"profile"`
	Messenger *string                  `json:"messenger"`
}

func (w *sendSingleMessengerWire) build() (*SendSingleMessengerResponse, error) {
	p := newPresence()
	r := &SendSingleMessengerResponse{
		GroupID:   need(p, "group_id", w.GroupID),
		MessageID: need(p, "message_id", w.MessageID),
		Status:    need(p, "status", w.Status),
		Receptor:  need(p, "receptor", w.Receptor),
		LocalID:   w.LocalID,
		Hide:      need(p, "hide", w.Hide),
		Cost:      need(p, "cost", w.Cost.number()),
		SendTime:  w.SendTime,
		Profile:   need(p, "profile", w.Profile),
		Messenger: need(p, "messenger", w.Messenger),
	}
	return r, p.err()
}

type bulkMessengerReceptorResultWire struct {
	MessageID *string      `json:"message_id"`
	Receptor  *string      `json:"receptor"`
	LocalID   *string      `json:"local_id"`
	Hide      *bool        `json:"hide"`
	Status    *int         `json:"status"`
	Cost      *wireDecimal `json:"cost"`
}

func (w *bulkMessengerReceptorResultWire) build(p *presence) BulkMessengerReceptorResult {
	return BulkMessengerReceptorResult{
		MessageID: w.MessageID,
		Receptor:  need(p, "receptor", w.Receptor),
		LocalID:   w.LocalID,
		Hide:      need(p, "hide", w.Hide),
		Status:    need(p, "status", w.Status),
		Cost:      need(p, "cost", w.Cost.number()),
	}
}

type sendBulkMessengerWire struct {
	GroupID    *string                            `json:"group_id"`
	Receptors  *[]bulkMessengerReceptorResultWire `json:"receptors"`
	Message    *string                            `json:"message"`
	SendTime   *time.Time                         `json:"send_time"`
	TotalCount *int                               `json:"total_count"`
	TotalCost  *wireDecimal                       `json:"total_cost"`
	Counts     *map[string]*int                   `json:"counts"`
	Profile    *string                            `json:"profile"`
	Messenger  *string                            `json:"messenger"`
}

func (w *sendBulkMessengerWire) build() (*SendBulkMessengerResponse, error) {
	p := newPresence()
	r := &SendBulkMessengerResponse{
		GroupID:    need(p, "group_id", w.GroupID),
		Receptors:  needList(p, "receptors", w.Receptors, (*bulkMessengerReceptorResultWire).build),
		Message:    need(p, "message", w.Message),
		SendTime:   w.SendTime,
		TotalCount: need(p, "total_count", w.TotalCount),
		TotalCost:  need(p, "total_cost", w.TotalCost.number()),
		Counts:     needMap(p, "counts", w.Counts),
		Profile:    need(p, "profile", w.Profile),
		Messenger:  need(p, "messenger", w.Messenger),
	}
	return r, p.err()
}

type p2pMessengerReceptorResultWire struct {
	MessageID *string      `json:"message_id"`
	Receptor  *string      `json:"receptor"`
	Message   *string      `json:"message"`
	LocalID   *string      `json:"local_id"`
	Hide      *bool        `json:"hide"`
	Status    *int         `json:"status"`
	Cost      *wireDecimal `json:"cost"`
}

func (w *p2pMessengerReceptorResultWire) build(p *presence) P2PMessengerReceptorResult {
	return P2PMessengerReceptorResult{
		MessageID: w.MessageID,
		Receptor:  need(p, "receptor", w.Receptor),
		Message:   need(p, "message", w.Message),
		LocalID:   w.LocalID,
		Hide:      need(p, "hide", w.Hide),
		Status:    need(p, "status", w.Status),
		Cost:      need(p, "cost", w.Cost.number()),
	}
}

type sendP2PMessengerWire struct {
	GroupID    *string                           `json:"group_id"`
	Receptors  *[]p2pMessengerReceptorResultWire `json:"receptors"`
	SendTime   *time.Time                        `json:"send_time"`
	TotalCount *int                              `json:"total_count"`
	TotalCost  *wireDecimal                      `json:"total_cost"`
	Counts     *map[string]*int                  `json:"counts"`
	Profile    *string                           `json:"profile"`
	Messenger  *string                           `json:"messenger"`
}

func (w *sendP2PMessengerWire) build() (*SendP2PMessengerResponse, error) {
	p := newPresence()
	r := &SendP2PMessengerResponse{
		GroupID:    need(p, "group_id", w.GroupID),
		Receptors:  needList(p, "receptors", w.Receptors, (*p2pMessengerReceptorResultWire).build),
		SendTime:   w.SendTime,
		TotalCount: need(p, "total_count", w.TotalCount),
		TotalCost:  need(p, "total_cost", w.TotalCost.number()),
		Counts:     needMap(p, "counts", w.Counts),
		Profile:    need(p, "profile", w.Profile),
		Messenger:  need(p, "messenger", w.Messenger),
	}
	return r, p.err()
}

type sendTemplateMessengerWire struct {
	GroupID    *string                            `json:"group_id"`
	MessageID  *string                            `json:"message_id"`
	Status     *WebServiceMessageStatus           `json:"status"`
	LocalID    *string                            `json:"local_id"`
	TemplateID *string                            `json:"template_id"`
	SendTime   *time.Time                         `json:"send_time"`
	ExpiryDate *time.Time                         `json:"expiry_date"`
	Cost       *wireDecimal                       `json:"cost"`
	Receptor   *string                            `json:"receptor"`
	Message    *string                            `json:"message"`
	Profile    *string                            `json:"profile"`
	Messenger  *string                            `json:"messenger"`
	Parameters *map[string]TemplateParameterValue `json:"parameters"`
}

func (w *sendTemplateMessengerWire) build() (*SendTemplateMessengerResponse, error) {
	p := newPresence()
	r := &SendTemplateMessengerResponse{
		GroupID:    need(p, "group_id", w.GroupID),
		MessageID:  need(p, "message_id", w.MessageID),
		Status:     need(p, "status", w.Status),
		LocalID:    w.LocalID,
		TemplateID: need(p, "template_id", w.TemplateID),
		SendTime:   w.SendTime,
		ExpiryDate: w.ExpiryDate,
		Cost:       need(p, "cost", w.Cost.number()),
		Receptor:   need(p, "receptor", w.Receptor),
		Message:    need(p, "message", w.Message),
		Profile:    need(p, "profile", w.Profile),
		Messenger:  need(p, "messenger", w.Messenger),
		Parameters: need(p, "parameters", w.Parameters),
	}
	return r, p.err()
}

type uploadMessengerFileWire struct {
	FileID *string `json:"file_id"`
}

func (w *uploadMessengerFileWire) build() (*UploadMessengerFileResponse, error) {
	p := newPresence()
	r := &UploadMessengerFileResponse{FileID: need(p, "file_id", w.FileID)}
	return r, p.err()
}

func buildMessengerStatusItem(w *statusItemWire, p *presence) MessengerStatusItem {
	return MessengerStatusItem(w.build(p))
}

type getMessengerStatusWire struct {
	Receptors *[]statusItemWire `json:"receptors"`
}

func (w *getMessengerStatusWire) build() (*GetMessengerStatusResponse, error) {
	p := newPresence()
	r := &GetMessengerStatusResponse{
		Receptors: needList(p, "receptors", w.Receptors, buildMessengerStatusItem),
	}
	return r, p.err()
}

func buildCancelledMessengerItem(w *cancelledItemWire, p *presence) CancelledMessengerItem {
	return CancelledMessengerItem(w.build(p))
}

type cancelMessengerWire struct{ cancelWire }

func (w *cancelMessengerWire) build() (*CancelMessengerResponse, error) {
	p := newPresence()
	r := &CancelMessengerResponse{
		CancelledMessages: needList(p, "cancelled_messages", w.CancelledMessages, buildCancelledMessengerItem),
		FailedToCancel:    needList(p, "failed_to_cancel", w.FailedToCancel, buildCancelledMessengerItem),
	}
	return r, p.err()
}
