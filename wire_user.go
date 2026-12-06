package adsefid

import "time"

type userInfoWire struct {
	Name          *string      `json:"name"`
	CompanyName   *string      `json:"company_name"`
	CreditLeft    *wireDecimal `json:"credit_left"`
	Email         *string      `json:"email"`
	Phone         *string      `json:"phone"`
	AccountStatus *string      `json:"account_status"`
}

func (w *userInfoWire) build() (*UserInfo, error) {
	p := newPresence()
	r := &UserInfo{
		Name:          need(p, "name", w.Name),
		CompanyName:   w.CompanyName,
		CreditLeft:    need(p, "credit_left", w.CreditLeft.number()),
		Email:         w.Email,
		Phone:         w.Phone,
		AccountStatus: need(p, "account_status", w.AccountStatus),
	}
	return r, p.err()
}

type userLineWire struct {
	LineNumber   *string       `json:"line_number"`
	LineSelector *LineSelector `json:"line_selector"`
	LineName     *string       `json:"line_name"`
	Enabled      *bool         `json:"enabled"`
}

func (w *userLineWire) build(p *presence) UserLine {
	return UserLine{
		LineNumber:   need(p, "line_number", w.LineNumber),
		LineSelector: need(p, "line_selector", w.LineSelector),
		LineName:     need(p, "line_name", w.LineName),
		Enabled:      need(p, "enabled", w.Enabled),
	}
}

type userLinesWire []userLineWire

func (w *userLinesWire) build() ([]UserLine, error) {
	p := newPresence()
	items := []userLineWire(*w)
	lines := needList(p, "data", &items, (*userLineWire).build)
	return lines, p.err()
}

type userProfileWire struct {
	ID        *string `json:"id"`
	Name      *string `json:"name"`
	Messenger *string `json:"messenger"`
}

func (w *userProfileWire) build(p *presence) UserProfile {
	return UserProfile{
		ID:        need(p, "id", w.ID),
		Name:      need(p, "name", w.Name),
		Messenger: need(p, "messenger", w.Messenger),
	}
}

type userProfilesWire []userProfileWire

func (w *userProfilesWire) build() ([]UserProfile, error) {
	p := newPresence()
	items := []userProfileWire(*w)
	profiles := needList(p, "data", &items, (*userProfileWire).build)
	return profiles, p.err()
}

type userTemplateWire struct {
	TemplateID  *string                            `json:"template_id"`
	Content     *string                            `json:"content"`
	Parameters  *map[string]*TemplateParameterType `json:"parameters"`
	State       *TemplateState                     `json:"state"`
	Description *string                            `json:"description"`
	CreatedAt   *time.Time                         `json:"created_at"`
	UpdatedAt   *time.Time                         `json:"updated_at"`
}

func (w *userTemplateWire) build(p *presence) UserTemplate {
	return UserTemplate{
		TemplateID:  need(p, "template_id", w.TemplateID),
		Content:     need(p, "content", w.Content),
		Parameters:  needMap(p, "parameters", w.Parameters),
		State:       need(p, "state", w.State),
		Description: w.Description,
		CreatedAt:   need(p, "created_at", w.CreatedAt),
		UpdatedAt:   need(p, "updated_at", w.UpdatedAt),
	}
}

type getUserTemplatesWire struct {
	Items *[]userTemplateWire `json:"items"`
	Total *int                `json:"total"`
}

func (w *getUserTemplatesWire) build() (*GetUserTemplatesResponse, error) {
	p := newPresence()
	r := &GetUserTemplatesResponse{
		Items: needList(p, "items", w.Items, (*userTemplateWire).build),
		Total: need(p, "total", w.Total),
	}
	return r, p.err()
}
