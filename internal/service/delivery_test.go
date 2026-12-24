package service

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

/* TestArchiveSupersedesControlNotice checks retries and recovery across two sessions. */
func TestArchiveSupersedesControlNotice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, ch := harness(t, func(context.Context, Session, string, Interact) (string, error) {
			return "done", nil
		})
		input(t, c, inbound("task", "work"))
		result := receive(t, ch, "result")
		takeover := func(id string) (View, Message) {
			t.Helper()
			v, err := c.Takeover(t.Context(), id)
			if err != nil {
				t.Fatal(err)
			}
			receive(t, ch, "notice")
			return v, receive(t, ch, "notice")
		}
		v, _ := takeover(result.Session)
		if err := c.Release(v.ID, v.Token, true); err != nil {
			t.Fatal(err)
		}
		available := receive(t, ch, "notice")
		input(t, c, inbound("new", "other"))
		other, paused := takeover(receive(t, ch, "notice").Session)
		for _, m := range []Message{available, result, paused} {
			input(t, c, Message{Kind: "receipt", ID: m.ID, Error: "offline"})
		}
		archive := inbound("archive", "")
		archive.Session = other.ID
		input(t, c, archive)
		if got := receive(t, ch, "notice"); !strings.Contains(got.Text, "暂不能归档") {
			t.Fatal(got)
		}
		archive = inbound("archive", v.Name)
		input(t, c, archive)
		if got := receive(t, ch, "notice"); !strings.Contains(got.Text, "已归档") {
			t.Fatal(got)
		}
		input(t, c, Message{Kind: "receipt", ID: available.ID, Error: "late failure"})
		if _, ok := c.retries[available.ID]; ok {
			t.Error("archived handoff still scheduled for retry")
		}
		check := func(phase string) {
			t.Helper()
			want := map[string]string{result.ID: "result", paused.ID: "notice"}
			for len(ch) > 0 {
				m := <-ch
				if want[m.ID] != m.Kind {
					t.Errorf("%s sent obsolete or duplicate delivery: %+v", phase, m)
				}
				delete(want, m.ID)
			}
			if len(want) != 0 {
				t.Errorf("%s lost deliveries: %v", phase, want)
			}
		}
		time.Sleep(6 * time.Second)
		synctest.Wait()
		check("retry")
		c.Stop()
		c.Wait()
		next, err := Open(c.s.dir, c.s.cfg, nil, func(m Message) { ch <- m }, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer next.Stop()
		check("restart")
	})
}

/* TestRecoveryDropsArchivedControlNotice checks snapshots that retained an archived handoff. */
func TestRecoveryDropsArchivedControlNotice(t *testing.T) {
	s := testState(t)
	out := s.route(inbound("new", "old"))
	r := s.Sessions[out.Session]
	r.Archived = true
	old := r.controlNotice("已恢复，可继续。")
	s.Notices[old.ID] = old
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	c, err := Open(s.dir, s.cfg, nil, func(m Message) { t.Errorf("replayed %+v", m) }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Stop()
	if _, ok := c.s.Notices[old.ID]; ok {
		t.Fatal("obsolete handoff survived recovery")
	}
}

/* TestProgressDuringApproval checks progress cannot invalidate an outstanding decision. */
func TestProgressDuringApproval(t *testing.T) {
	callbacks := make(chan Interact, 1)
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		callbacks <- ask
		m, e := ask(ctx, Message{Kind: "approval", Text: "allow?"})
		return m.Op, e
	})
	input(t, c, inbound("task", "go"))
	q := receive(t, ch, "approval")
	if _, e := (<-callbacks)(t.Context(), Message{Kind: "progress", Text: "other"}); e != nil {
		t.Fatal(e)
	}
	m := inbound("allow", "")
	m.Task, m.Request = q.Task, q.Request
	input(t, c, m)
	for event := range ch {
		if event.Kind == "progress" && event.State == "running" && event.Text == "other" {
			t.Fatal("invalidated decision before response")
		}
		if event.Kind == "result" {
			if event.Text != "allow" {
				t.Fatal(event)
			}
			return
		}
	}
}

/* TestResultRetry resends only the failed result and stops on acknowledgement. */
func TestResultRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runs := 0
		c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
			runs++
			return "done", nil
		})
		input(t, c, inbound("task", "once"))
		original := receive(t, ch, "result")
		receipt := Message{Kind: "receipt", ID: original.ID, Error: "network"}
		input(t, c, receipt)
		input(t, c, receipt)
		retried := receive(t, ch, "result")
		if retried.ID != original.ID || retried.Task != original.Task || retried.Text != "done" {
			t.Fatal(retried)
		}
		receipt.Error = ""
		input(t, c, receipt)
		time.Sleep(5 * time.Minute)
		if runs != 1 || len(ch) != 0 || len(c.s.Notices) != 0 {
			t.Fatal("unexpected replay", runs, len(ch))
		}
	})
}
