package main

import (
	"testing"
	"time"

	waBinary "go.mau.fi/whatsmeow/binary"
)

func TestParseDisappear(t *testing.T) {
	cases := map[string]time.Duration{"off": 0, "": 0, "24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "90d": 90 * 24 * time.Hour}
	for in, want := range cases {
		got, err := parseDisappear(in)
		if err != nil || got != want {
			t.Fatalf("parseDisappear(%q)=%v,%v want %v", in, got, err, want)
		}
	}
	if _, err := parseDisappear("xd"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseOnOff(t *testing.T) {
	if v, err := parseOnOff("ON"); err != nil || !v {
		t.Fatal("on")
	}
	if v, err := parseOnOff("off"); err != nil || v {
		t.Fatal("off")
	}
	if _, err := parseOnOff("maybe"); err == nil {
		t.Fatal("expected error")
	}
}

func TestJSONToNodeRoundTrip(t *testing.T) {
	n, err := jsonToNode(map[string]any{"tag": "a", "attrs": map[string]any{"k": "v"}, "content": []any{map[string]any{"tag": "b", "content": "txt"}}})
	if err != nil {
		t.Fatal(err)
	}
	kids, ok := n.Content.([]waBinary.Node)
	if !ok || len(kids) != 1 || kids[0].Tag != "b" || kids[0].Content != "txt" {
		t.Fatalf("bad node: %+v", n)
	}
	m := nodeToMap(n)
	if m["tag"] != "a" {
		t.Fatalf("bad map: %v", m)
	}
	if _, err := jsonToNode(map[string]any{"attrs": map[string]any{}}); err == nil {
		t.Fatal("missing tag must fail")
	}
}

func TestSafeMediaName(t *testing.T) {
	for in, want := range map[string]string{"..": "_", "": "_", "a/b": "a_b", "..x": "x", "Mãe": "Mãe"} {
		if got := safeMediaName(in); got != want {
			t.Fatalf("safeMediaName(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCleanTermAndSkipChat(t *testing.T) {
	if got := cleanTerm("a\x1b[31mb\nc"); got != "a [31mb c" {
		t.Fatalf("cleanTerm=%q", got)
	}
	for _, j := range []string{"status@broadcast", "123@newsletter", "x@broadcast"} {
		if !skipAutoreplyChat(j) {
			t.Fatalf("should skip %s", j)
		}
	}
	if skipAutoreplyChat("1@s.whatsapp.net") || skipAutoreplyChat("1@g.us") {
		t.Fatal("should not skip normal chats")
	}
}
