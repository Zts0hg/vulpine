/* Package service coordinates installed channel services and their independent project sessions. */
package service

import "errors"

/* Item describes a selectable conversation. */
type Item struct {
	Session string `json:"session"`
	Name    string `json:"name"`
	State   string `json:"state"`
}

/* Message carries a versioned service event, request or receipt over standard I/O. */
type Message struct {
	Kind      string   `json:"kind,omitempty"`
	ID        string   `json:"id,omitempty"`
	App       string   `json:"app,omitempty"`
	Package   string   `json:"package,omitempty"`
	Config    string   `json:"config,omitempty"`
	Chat      string   `json:"chat,omitempty"`
	User      string   `json:"user,omitempty"`
	Project   string   `json:"project,omitempty"`
	Op        string   `json:"op,omitempty"`
	Text      string   `json:"text,omitempty"`
	Session   string   `json:"session,omitempty"`
	Task      string   `json:"task,omitempty"`
	Request   string   `json:"request,omitempty"`
	Reply     string   `json:"reply,omitempty"`
	Name      string   `json:"name,omitempty"`
	State     string   `json:"state,omitempty"`
	Error     string   `json:"error,omitempty"`
	ExpiresAt int64    `json:"expiresAt,omitempty"`
	Version   int      `json:"version,omitempty"`
	Group     bool     `json:"group,omitempty"`
	Allowed   []string `json:"allowed,omitempty"`
	Projects  []string `json:"projects,omitempty"`
	Options   []string `json:"options,omitempty"`
	Items     []Item   `json:"items,omitempty"`
}

/* Validate rejects unknown frames and actions before dispatch. */
func (m Message) Validate() error {
	if m.Version != 0 && m.Version != 1 {
		return errors.New("invalid service frame or unsupported version")
	}
	switch m.Kind {
	case "init":
		if m.Version == 1 && m.Package != "" && len(m.Projects) > 0 && m.Config != "" {
			return nil
		}
	case "ready":
		if m.Version == 1 && m.App != "" {
			return nil
		}
	case "access", "resolve":
		access := m.Kind == "access" && m.User != ""
		resolve := m.Kind == "resolve" && m.User == "" && m.Allowed == nil
		if (access || resolve) && m.ID != "" && m.Chat != "" && !m.Group &&
			m.Op == "" && m.Text == "" && m.Project == "" && m.Session == "" &&
			m.Task == "" && m.Request == "" && m.Reply == "" && m.ExpiresAt == 0 &&
			m.App == "" && m.Package == "" && m.Config == "" && m.Name == "" &&
			m.State == "" && m.Error == "" && m.Projects == nil && m.Options == nil && m.Items == nil {
			return nil
		}
	case "input":
		if m.User != "" && m.Chat != "" && m.ID != "" {
			switch m.Op {
			case "task", "new", "sessions", "select", "archive", "restore", "projects", "project", "answer", "allow", "deny", "cancel":
				return nil
			}
		}
	case "notice", "sessions", "projects", "progress", "question", "approval", "result":
		if m.ID != "" && m.Chat != "" {
			return nil
		}
	case "ack", "receipt":
		if m.ID != "" {
			return nil
		}
	case "error":
		if m.Error != "" {
			return nil
		}
	}
	return errors.New("invalid service frame or unsupported version")
}
