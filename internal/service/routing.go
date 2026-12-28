package service

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

func (r *Session) matches(m Message) bool {
	return r != nil && r.Project == m.Project && r.Chat == m.Chat && r.Group == m.Group && (r.Group || r.Owner == m.User)
}

func (s *store) choices(m Message) []Item {
	var items []Item
	for _, r := range s.Sessions {
		if r.matches(m) {
			state := r.Control
			if r.Archived {
				state = "archived"
			}
			items = append(items, Item{r.ID, r.Name, state})
		}
	}
	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(a.Name, b.Name) })
	return items
}

func notice(m Message, text string) Message {
	return Message{ID: newID(), Kind: "notice", User: m.User, Chat: m.Chat, Group: m.Group, Project: m.Project, Reply: m.ID, Text: text}
}

func (r *Session) reply(m Message, text string) Message {
	out := notice(m, text)
	out.Session = r.ID
	out.Name = r.Name
	return out
}

/*
router serializes ordinary inputs. It may release the coordinator lock for
Git operations only. All metadata changes follow those operations so other
tasks can persist independently without publishing a partial admission.
*/
type router struct {
	*store
	ctx       context.Context
	workspace func(func())
}

/*
invalidateProject rechecks private access outside ordinary routing. An
empty saved value requires reselection. A missing key still means first use.
*/
func (s *store) invalidateProject(m Message) bool {
	if m.Group {
		return false
	}
	k := key(m.Chat, m.User)
	saved := s.Projects[k]
	_, registered := s.cfg.Projects[saved]
	if saved == "" || (registered && slices.Contains(m.Allowed, saved)) {
		return false
	}
	s.Projects[k] = ""
	return true
}

/* route resolves an authorized project before selecting a session. */
func (s router) route(m Message, paused ...string) Message {
	m.Text = strings.TrimSpace(m.Text)
	var allowed []string
	for _, id := range m.Allowed {
		if _, ok := s.cfg.Projects[id]; ok && !slices.Contains(allowed, id) {
			allowed = append(allowed, id)
		}
	}
	slices.Sort(allowed)
	if m.Group {
		if len(allowed) == 0 {
			return notice(m, "你无权使用该项目。")
		}
		if !slices.Contains(allowed, m.Project) {
			return notice(m, "当前群未绑定项目或你没有权限。")
		}
		if m.Op == "project" || m.Op == "projects" {
			return notice(m, "本群已绑定 "+m.Project+"，请到对应群或私聊切换。")
		}
	} else {
		k := key(m.Chat, m.User)
		/* Only a missing key permits first-use selection. Keep an empty
		   value after revocation until the sender chooses again. A linked
		   task overrides m.Project for this turn only. */
		saved, seen := s.Projects[k]
		selection := saved
		if !slices.Contains(allowed, selection) {
			selection = ""
		}
		defer func() {
			if s.ctx.Err() == nil && selection != saved {
				s.Projects[k] = selection
			}
		}()
		origin := m.Project
		m.Project = selection
		if len(allowed) == 0 {
			return notice(m, "你无权使用该项目。")
		}
		// A private selector carries its original project. Never reinterpret
		// its buttons against a newer preference, even for the archive view.
		switch m.Op {
		case "sessions", "select", "archive", "restore":
			if origin != "" && origin != selection {
				return notice(m, "会话卡片已失效，请重新使用 /session。")
			}
		}
		if m.Op == "project" {
			if !slices.Contains(allowed, m.Text) {
				return notice(m, "无权选择该项目。")
			}
			m.Project = m.Text
			selection = m.Text
			return notice(m, "已选 "+m.Project+"，请发送任务。")
		}
		if ref := s.Sessions[m.Session]; ref != nil && ref.Chat == m.Chat && !ref.Group && ref.Owner == m.User && m.Op == "task" {
			m.Project = ref.Project
		}
		if !seen && m.Project == "" && len(allowed) == 1 {
			m.Project = allowed[0]
			selection = m.Project
		}
		if !slices.Contains(allowed, m.Project) {
			m.Project = ""
		}
		if m.Op == "projects" || m.Project == "" {
			out := notice(m, "请选择项目，选好后请重新发送任务。")
			out.Kind = "projects"
			out.Options = allowed
			return out
		}
	}
	return s.conversation(m, paused)
}

/* conversation separates a one-turn linked reply from a persistent user preference. */
func (s router) conversation(m Message, paused []string) Message {
	choices := s.choices(m)
	var active []Item
	for _, v := range choices {
		if v.State != "archived" {
			active = append(active, v)
		}
	}
	k := key(m.Project, m.Chat, m.User, fmt.Sprint(m.Group))
	picker := func() Message {
		out := notice(m, "请选择会话，选好后请重新发送任务。")
		out.Kind = "sessions"
		out.Items = choices
		if m.Op == "sessions" && m.Text == "archived" {
			out.State = "archived"
		}
		return out
	}
	if m.Op == "sessions" {
		return picker()
	}
	if m.Op == "task" && m.Text == "" {
		return notice(m, "请发送任务内容。")
	}
	created := m.Op == "new" || m.Op == "task" && len(active) == 0 && m.Session == ""
	if created {
		name := m.Text
		if m.Op == "task" || name == "" {
			name = "会话-" + newID()[:6]
		}
		if len([]rune(name)) > 80 || strings.ContainsAny(name, "\r\n\x00") {
			return notice(m, "会话名称无效。")
		}
		for _, v := range choices {
			if v.Name == name {
				return picker()
			}
		}
		var r *Session
		var err error
		s.workspace(func() {
			r, err = s.create(s.ctx, m, name)
			if err == nil && m.Op == "task" && !s.valid(s.ctx, r) {
				r = nil
			}
		})
		if s.ctx.Err() != nil {
			return Message{}
		}
		if err != nil || r == nil {
			return notice(m, "无法创建独立工作目录，请在本地检查项目。")
		}
		s.Sessions[r.ID] = r
		s.creating = append(s.creating, filepath.Join(s.dir, "creating-"+r.ID))
		if m.Op == "new" {
			s.Choices[k] = r.ID
			return r.reply(m, "已创建并选中 "+name+" #"+r.ID)
		}
		m.Session = r.ID
	}
	if m.Session == "" {
		switch m.Op {
		case "select", "archive", "restore":
			for _, v := range choices {
				if v.Name == m.Text || v.Session == m.Text {
					if m.Session != "" {
						return picker()
					}
					m.Session = v.Session
				}
			}
		case "task":
			if len(active) == 1 {
				m.Session = active[0].Session
			} else {
				m.Session = s.Choices[k]
			}
		}
	}
	r := s.Sessions[m.Session]
	if !r.matches(m) {
		return picker()
	}
	if m.Op == "archive" {
		if s.busy(r.ID) || r.Control != "remote" {
			return r.reply(m, "会话使用中，暂不能归档。")
		}
		r.Archived = true
		for i, v := range s.Choices {
			if v == r.ID {
				delete(s.Choices, i)
			}
		}
		return r.reply(m, "已归档，保留分支和文件。")
	}
	if r.Archived && m.Op != "restore" {
		return picker()
	}
	if m.Op == "select" {
		s.Choices[k] = r.ID
		return r.reply(m, "已选中 "+r.Name+"，请发送任务。")
	}
	if m.Op == "task" && r.Control != "remote" {
		return r.reply(m, "已申请或完成本地接管，暂不接收任务。请在恢复后重新发送。")
	}
	if m.Op == "task" && slices.Contains(paused, r.ID) {
		return r.reply(m, "消息到达时会话已暂停，任务未排入队列。请确认恢复后重新发送。")
	}
	if !created {
		snapshot := *r
		var valid bool
		s.workspace(func() { valid = s.valid(s.ctx, &snapshot) })
		if s.ctx.Err() != nil {
			return Message{}
		}
		if !valid {
			return r.reply(m, "工作目录不可用，请在本地检查。")
		}
		if m.Op == "task" && r.Control != "remote" {
			return r.reply(m, "已申请或完成本地接管，暂不接收任务。请在恢复后重新发送。")
		}
	}
	if m.Op == "restore" {
		r.Archived = false
		return r.reply(m, "已恢复 "+r.Name)
	}
	if m.Op != "task" {
		return r.reply(m, "请发送任务内容。")
	}
	out := r.reply(m, "排队中")
	out.Kind = "progress"
	out.State = "queued"
	out.Task = newID()
	s.Pending[out.Task] = out
	return out
}
