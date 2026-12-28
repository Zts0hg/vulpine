package service

import (
	"encoding/json"
	"testing"
)

/* TestServiceMessages checks the channel contract independently of the service process. */
func TestServiceMessages(t *testing.T) {
	for _, input := range []string{
		`{"kind":"init","version":1,"package":"sample","projects":["client"],"config":"channel.json"}`,
		`{"kind":"ready","version":1,"app":"a"}`,
		`{"kind":"input","id":"m","chat":"c","user":"u","allowed":["client"],"op":"task","text":"hello"}`,
		`{"kind":"access","id":"m","chat":"c","user":"u"}`,
		`{"kind":"access","id":"m","chat":"c","user":"u","allowed":["client"],"version":1}`,
		`{"kind":"progress","id":"e","chat":"c","task":"t","state":"running"}`,
	} {
		var msg Message
		if err := json.Unmarshal([]byte(input), &msg); err != nil || msg.Validate() != nil {
			t.Fatal(input, err)
		}
	}
	for _, bad := range []string{`{"kind":"ready","version":2,"app":"a"}`, `{"kind":"input","op":"takeover"}`, `{"kind":"unknown"}`} {
		var m Message
		if json.Unmarshal([]byte(bad), &m) == nil && m.Validate() == nil {
			t.Fatal(bad)
		}
	}
}

/* TestAccessFrameFields prevents a private access update from carrying any operation. */
func TestAccessFrameFields(t *testing.T) {
	for _, m := range []Message{
		{Kind: "resolve", ID: "m"},
		{Kind: "resolve", ID: "m", Chat: "c", Allowed: []string{"a"}},
		{Kind: "resolve", ID: "m", Chat: "c", User: "u"},
		{Kind: "resolve", ID: "m", Chat: "c", Op: "task", Text: "ignored"},
	} {
		if m.Validate() == nil {
			t.Errorf("accepted an invalid lookup: %+v", m)
		}
	}
	for _, extra := range []string{
		`"version":2`, `"id":""`, `"chat":""`, `"user":""`, `"group":true`, `"op":"task"`,
		`"text":"run"`, `"project":"a"`, `"task":"t"`, `"session":"s"`, `"request":"r"`,
		`"reply":"m"`, `"app":"a"`, `"package":"p"`, `"config":"cfg"`, `"expiresAt":1`,
		`"name":"test"`, `"state":"done"`, `"error":"failed"`, `"items":[]`, `"options":[]`, `"projects":[]`,
	} {
		m := Message{Kind: "access", ID: "m", Chat: "c", User: "u"}
		if err := json.Unmarshal([]byte("{"+extra+"}"), &m); err != nil {
			t.Fatal(err)
		}
		if m.Validate() == nil {
			t.Errorf("accepted extra or invalid field %s", extra)
		}
	}
}
