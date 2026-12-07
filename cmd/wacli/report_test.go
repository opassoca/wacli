package main

import (
	"testing"
	"time"

	"github.com/openclaw/wacli/internal/store"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

func TestBuildSpamListNodeAndMessageEvidence(t *testing.T) {
	target := types.NewJID("5521999998888", types.DefaultUserServer)
	known := false
	node, err := buildSpamListNode(spamListOptions{
		Target:    target,
		Flow:      "overflow_menu_report",
		KnownChat: &known,
		Messages: []store.Message{
			{
				ChatJID:   target.String(),
				MsgID:     "MSG1",
				SenderJID: target.String(),
				Timestamp: time.Unix(1790000000, 0).UTC(),
				Text:      "spam text",
			},
			{
				ChatJID:   target.String(),
				MsgID:     "MSG2",
				SenderJID: target.String(),
				Timestamp: time.Unix(1790000010, 0).UTC(),
				MediaType: "image",
			},
		},
	})
	if err != nil {
		t.Fatalf("buildSpamListNode: %v", err)
	}
	if node.Tag != "spam_list" || node.Attrs["jid"] != target.String() || node.Attrs["spam_flow"] != "overflow_menu_report" || node.Attrs["is_known_chat"] != "false" {
		t.Fatalf("unexpected spam_list node: %+v", node)
	}
	kids, ok := node.Content.([]waBinary.Node)
	if !ok || len(kids) != 2 {
		t.Fatalf("expected 2 message children, got %+v", node.Content)
	}
	if kids[0].Tag != "message" || kids[0].Attrs["id"] != "MSG1" || kids[0].Attrs["type"] != "text" || kids[0].Attrs["t"] != "1790000000" {
		t.Fatalf("unexpected first message child: %+v", kids[0])
	}
	if kids[1].Attrs["type"] != "media" {
		t.Fatalf("expected media type on second child: %+v", kids[1])
	}
	rawKids, ok := kids[1].Content.([]waBinary.Node)
	if !ok || len(rawKids) != 1 || rawKids[0].Tag != "raw" || rawKids[0].Attrs["v"] != "7" || rawKids[0].Attrs["mediatype"] != "image" {
		t.Fatalf("unexpected raw media child: %+v", kids[1].Content)
	}
}

func TestBuildBizFeedbackNode(t *testing.T) {
	j := types.NewJID("5521988887777", types.DefaultUserServer)
	n, err := buildBizFeedbackNode(j, "not_interested", false)
	if err != nil {
		t.Fatalf("buildBizFeedbackNode: %v", err)
	}
	if n.Tag != "user_feedback" || n.Attrs["jid"] != j.String() || n.Attrs["action"] != "set_preference" || n.Attrs["feedback"] != "not_interested" {
		t.Fatalf("unexpected node: %+v", n)
	}
	if _, err := buildBizFeedbackNode(j, "invalid_pref", false); err == nil {
		t.Fatal("expected error for invalid preference")
	}
}

func TestGroupsPhotoAndSendContactBackwardCompat(t *testing.T) {
	g := newGroupsCmd(&rootFlags{readOnly: true, storeDir: t.TempDir()})
	g.SetArgs([]string{"photo", "123@g.us", "does-not-exist.png"})
	if err := g.Execute(); err == nil || !containsAny(err.Error(), "read-only") {
		t.Fatalf("expected read-only error for positional groups photo, got %v", err)
	}

	s := newSendCmd(&rootFlags{readOnly: true, storeDir: t.TempDir()})
	s.SetArgs([]string{"contact", "15551234567", "--name", "Jane", "--phone", "+15551234567"})
	if err := s.Execute(); err == nil || !containsAny(err.Error(), "read-only") {
		t.Fatalf("expected read-only error for positional send contact, got %v", err)
	}

	r := newReportCmd(&rootFlags{readOnly: true, storeDir: t.TempDir()})
	r.SetArgs([]string{"user", "15551234567"})
	if err := r.Execute(); err == nil || !containsAny(err.Error(), "read-only") {
		t.Fatalf("expected read-only error for report user, got %v", err)
	}

	p := newPresenceCmd(&rootFlags{readOnly: true, storeDir: t.TempDir()})
	p.SetArgs([]string{"subscribe", "15551234567"})
	if err := p.Execute(); err == nil || !containsAny(err.Error(), "read-only") {
		t.Fatalf("expected read-only error for positional presence subscribe, got %v", err)
	}
}

func containsAny(s string, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexString(s, sub) >= 0)
}

func indexString(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
