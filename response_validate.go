package adsefid

import "fmt"

// validator is implemented by response types that can report a required field
// the service omitted from a success envelope. A required slice or map is
// missing when nil, because an empty JSON array or object decodes non-nil.
type validator interface{ validate() error }

type userLines []UserLine

type userProfiles []UserProfile

type requirement struct {
	field   string
	present bool
}

func has(field string, present bool) requirement {
	return requirement{field: field, present: present}
}

func require(requirements ...requirement) error {
	for _, r := range requirements {
		if !r.present {
			return fmt.Errorf("response is missing required field %q", r.field)
		}
	}
	return nil
}

func validateEach[T validator](field string, items []T) error {
	for i, item := range items {
		if err := item.validate(); err != nil {
			return fmt.Errorf("%s[%d]: %w", field, i, err)
		}
	}
	return nil
}

func validateAll(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func (r SendSingleSmsResponse) validate() error {
	return require(has("group_id", r.GroupID != ""), has("message_id", r.MessageID != ""), has("line_number", r.LineNumber != ""),
		has("cost", r.Cost != ""), has("receptor", r.Receptor != ""))
}

func (r BulkSmsReceptorResult) validate() error { return require(has("cost", r.Cost != "")) }

func (r SendBulkSmsResponse) validate() error {
	return validateAll(
		require(has("group_id", r.GroupID != ""), has("receptors", r.Receptors != nil), has("message", r.Message != ""),
			has("line_number", r.LineNumber != ""), has("counts", r.Counts != nil), has("total_cost", r.TotalCost != "")),
		validateEach("receptors", r.Receptors))
}

func (r P2PSmsMessageResult) validate() error { return require(has("cost", r.Cost != "")) }

func (r SendP2PSmsResponse) validate() error {
	return validateAll(
		require(has("group_id", r.GroupID != ""), has("messages", r.Messages != nil), has("line_number", r.LineNumber != ""),
			has("total_cost", r.TotalCost != ""), has("counts", r.Counts != nil)),
		validateEach("messages", r.Messages))
}

func (r SendTemplateSmsResponse) validate() error {
	return require(has("group_id", r.GroupID != ""), has("message_id", r.MessageID != ""), has("line_number", r.LineNumber != ""),
		has("template_id", r.TemplateID != ""), has("cost", r.Cost != ""), has("receptor", r.Receptor != ""), has("message", r.Message != ""))
}

func (i SmsStatusItem) validate() error {
	return require(has("message_id", i.MessageID != ""), has("receptor", i.Receptor != ""))
}

func (r GetSmsStatusResponse) validate() error {
	return validateAll(require(has("receptors", r.Receptors != nil)), validateEach("receptors", r.Receptors))
}

func (r CancelSmsResponse) validate() error {
	return require(has("cancelled_messages", r.CancelledMessages != nil), has("failed_to_cancel", r.FailedToCancel != nil))
}

func (m ReceivedSmsMessage) validate() error {
	return require(has("line_number", m.LineNumber != ""), has("receive_date", !m.ReceiveDate.IsZero()), has("sender", m.Sender != ""))
}

func (r GetReceivedSmsResponse) validate() error {
	return validateAll(require(has("messages", r.Messages != nil)), validateEach("messages", r.Messages))
}

func (r SendSingleMessengerResponse) validate() error {
	return require(has("group_id", r.GroupID != ""), has("message_id", r.MessageID != ""), has("receptor", r.Receptor != ""),
		has("cost", r.Cost != ""), has("profile", r.Profile != ""), has("messenger", r.Messenger != ""))
}

func (r BulkMessengerReceptorResult) validate() error { return require(has("cost", r.Cost != "")) }

func (r SendBulkMessengerResponse) validate() error {
	return validateAll(
		require(has("group_id", r.GroupID != ""), has("receptors", r.Receptors != nil), has("message", r.Message != ""),
			has("total_cost", r.TotalCost != ""), has("counts", r.Counts != nil), has("profile", r.Profile != ""), has("messenger", r.Messenger != "")),
		validateEach("receptors", r.Receptors))
}

func (r P2PMessengerReceptorResult) validate() error { return require(has("cost", r.Cost != "")) }

func (r SendP2PMessengerResponse) validate() error {
	return validateAll(
		require(has("group_id", r.GroupID != ""), has("receptors", r.Receptors != nil), has("total_cost", r.TotalCost != ""),
			has("counts", r.Counts != nil), has("profile", r.Profile != ""), has("messenger", r.Messenger != "")),
		validateEach("receptors", r.Receptors))
}

func (r SendTemplateMessengerResponse) validate() error {
	return require(has("group_id", r.GroupID != ""), has("message_id", r.MessageID != ""), has("template_id", r.TemplateID != ""),
		has("cost", r.Cost != ""), has("receptor", r.Receptor != ""), has("message", r.Message != ""),
		has("profile", r.Profile != ""), has("messenger", r.Messenger != ""))
}

func (r UploadMessengerFileResponse) validate() error { return require(has("file_id", r.FileID != "")) }

func (i MessengerStatusItem) validate() error {
	return require(has("message_id", i.MessageID != ""), has("receptor", i.Receptor != ""))
}

func (r GetMessengerStatusResponse) validate() error {
	return validateAll(require(has("receptors", r.Receptors != nil)), validateEach("receptors", r.Receptors))
}

func (r CancelMessengerResponse) validate() error {
	return require(has("cancelled_messages", r.CancelledMessages != nil), has("failed_to_cancel", r.FailedToCancel != nil))
}

func (i UserInfo) validate() error {
	return require(has("name", i.Name != ""), has("credit_left", i.CreditLeft != ""), has("account_status", i.AccountStatus != ""))
}

func (l UserLine) validate() error { return require(has("line_number", l.LineNumber != "")) }

func (l userLines) validate() error {
	return validateAll(require(has("data", l != nil)), validateEach("data", l))
}

func (p UserProfile) validate() error {
	return require(has("id", p.ID != ""), has("messenger", p.Messenger != ""))
}

func (p userProfiles) validate() error {
	return validateAll(require(has("data", p != nil)), validateEach("data", p))
}

func (t UserTemplate) validate() error {
	return require(has("template_id", t.TemplateID != ""), has("content", t.Content != ""), has("parameters", t.Parameters != nil),
		has("state", t.State != ""), has("created_at", !t.CreatedAt.IsZero()), has("updated_at", !t.UpdatedAt.IsZero()))
}

func (r GetUserTemplatesResponse) validate() error {
	return validateAll(require(has("items", r.Items != nil)), validateEach("items", r.Items))
}
