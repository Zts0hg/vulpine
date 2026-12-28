package service

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

/* Project grants a checkout and selected personal resources. */
type Project struct {
	Root                                          string
	PersonalMCP, PersonalSkills, PersonalPackages []string
}

/* Config specifies local service policy with optional limit overrides. */
type Config struct {
	Projects                                                     map[string]Project
	Concurrency, QueueSeconds, RunSeconds, WaitSeconds, MaxTurns int
	/* InitializeSession creates empty history before publishing the new worktree. */
	InitializeSession func(workDir, storage string) (string, error) `json:"-"`
}

/* Session binds a chat to one independent feature checkout. */
type Session struct {
	ID, Name, Project, Chat, Owner, Root, Dir, Branch, Control string
	TaskIdentity                                               string `json:",omitempty"`
	ProjectIdentity                                            string `json:",omitempty"`
	ProjectGitDir                                              string `json:",omitempty"`
	RuntimeID                                                  string
	Group, Archived                                            bool
	LocalMCPUncertain                                          bool `json:",omitempty"`
}

/* View exposes local operator metadata and the token of a new attachment. */
type View struct {
	ID, Project, Chat, Name, Dir, State, Token string
	Pending                                    int
}

/* metadata is the atomic unit of persisted admission, ownership and delivery. */
type metadata struct {
	Version           int
	Sessions          map[string]*Session
	Projects, Choices map[string]string
	Seen              map[string]time.Time
	Pending, Notices  map[string]Message
	Routes            map[string]string `json:",omitempty"`
}

/* store has one writer under the service coordinator lock. */
type store struct {
	metadata
	dir      string
	cfg      Config
	creating []string
}

func newID() string { return rand.Text()[:12] }

/*
publicationMarker lives in the service directory so an omitted application
directory cannot masquerade as first use after an incomplete restore.
*/
func publicationMarker(dir string) string {
	return filepath.Join(filepath.Dir(dir), filepath.Base(dir)+".published")
}

/*
canInitialize permits a fresh ledger only before the first publication.
An interrupted first checkout can leave both files and an empty runtime.
Each must have its own creation marker if state.json was never published.
*/
func canInitialize(dir string) bool {
	for _, path := range []string{publicationMarker(dir), filepath.Join(dir, "state.json")} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return false
		}
	}
	for _, name := range []string{"worktrees", "runtime"} {
		entries, err := os.ReadDir(filepath.Join(dir, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return false
		}
		for _, entry := range entries {
			info, err := os.Lstat(filepath.Join(dir, "creating-"+entry.Name()))
			if err != nil || !info.Mode().IsRegular() {
				return false
			}
		}
	}
	return true
}

/* openStore recovers ownership and converts unfinished work to notices without replay. */
func openStore(dir string, cfg Config) (*store, error) {
	dir = filepath.Clean(dir)
	s := &store{dir: dir, cfg: cfg}
	data, e := os.ReadFile(filepath.Join(dir, "state.json"))
	if errors.Is(e, os.ErrNotExist) {
		if !canInitialize(dir) {
			return nil, errors.New("service state is missing, restore state.json before starting")
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
		s.metadata = metadata{1, map[string]*Session{}, map[string]string{}, map[string]string{}, map[string]time.Time{}, map[string]Message{}, map[string]Message{}, nil}
		/* Establish an empty baseline before any marker can be published.
		A failed first admission must still leave a recoverable empty store. */
		return s, s.writeState()
	}
	if e != nil {
		return nil, e
	}
	if json.Unmarshal(data, &s.metadata) != nil || s.Version != 1 || s.Sessions == nil || s.Pending == nil || s.Projects == nil || s.Choices == nil || s.Seen == nil || s.Notices == nil {
		return nil, errors.New("invalid service state, restore state.json before starting")
	}
	/* Earlier snapshots may retain a handoff after archive. Interrupted
	   takeovers also supersede the last recorded ownership notice. */
	for key, n := range s.Notices {
		r := s.Sessions[n.Session]
		if n.Kind == "notice" && r != nil && (r.Archived || r.Control == "draining") {
			delete(s.Notices, key)
		}
	}
	for id, r := range s.Sessions {
		if r == nil || r.ID != id || len(id) != 12 || !filepath.IsLocal(id) || filepath.Base(id) != id {
			return nil, errors.New("invalid stored session identity")
		}
		s.recoverWorkspace(r)
		if r.Control == "draining" {
			r.Control = "remote"
			if !r.Archived {
				msg := r.controlNotice("上次接管已中断，已恢复，可继续。")
				s.Notices[msg.ID] = msg
			}
		}
		if r.Control != "remote" && r.Control != "local" {
			return nil, errors.New("invalid controller")
		}
	}
	for id, m := range s.Pending {
		if s.Sessions[m.Session] == nil {
			return nil, errors.New("invalid pending task")
		}
		m.ID = newID()
		m.Kind = "result"
		m.Text = "上次任务中断，请检查后继续。"
		if m.State == pendingMCPUncertain {
			m.Text += "\n" + mcpWarning
		}
		m.State = "interrupted"
		s.Notices[m.ID] = m
		delete(s.Pending, id)
	}
	return s, s.save()
}

/* save publishes admissions and their worktrees together before removing creation markers. */
func (s *store) save() error {
	/* Even a selector with no sessions has a durable delivery ID. Record
	   publication before acknowledging it, and never replace the marker. */
	marker, err := os.OpenFile(publicationMarker(s.dir), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		if err := errors.Join(marker.Sync(), marker.Close()); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return err
	} else if info, err := os.Lstat(publicationMarker(s.dir)); err != nil || !info.Mode().IsRegular() {
		return errors.New("invalid service publication marker")
	}
	return s.writeState()
}

/*
writeState has a single commit point. A caller can treat every error
as proof that its new controller, notices and admissions were not published.
*/
func (s *store) writeState() error {
	tmp, e := os.CreateTemp(s.dir, ".state-")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	e = json.NewEncoder(tmp).Encode(s.metadata)
	if e = errors.Join(e, tmp.Sync(), tmp.Close()); e != nil {
		return e
	}
	if e = os.Rename(tmp.Name(), filepath.Join(s.dir, "state.json")); e != nil {
		return e
	}
	for _, marker := range s.creating {
		_ = os.Remove(marker)
	}
	s.creating = nil
	return nil
}

/* reserve records an opaque delivery ID for at least one day within an application. */
func (s *store) reserve(m Message, now time.Time) bool {
	for k, t := range s.Seen {
		if now.Sub(t) > 24*time.Hour {
			delete(s.Seen, k)
		}
	}
	if _, ok := s.Seen[m.ID]; ok {
		return false
	}
	s.Seen[m.ID] = now
	return true
}

func (s *store) busy(id string) bool {
	for _, m := range s.Pending {
		if m.Session == id {
			return true
		}
	}
	return false
}

func key(parts ...string) string { b, _ := json.Marshal(parts); return string(b) }
