package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/openclaw/wacli/internal/out"
	"go.mau.fi/whatsmeow"
)

// runLive opens the store, connects and runs fn against the live whatsmeow client.
func runLive(flags *rootFlags, write bool, fn func(ctx context.Context, cli *whatsmeow.Client) error) error {
	if write {
		if err := flags.requireWritable(); err != nil {
			return err
		}
	}
	ctx, cancel := withTimeout(context.Background(), flags)
	defer cancel()
	a, lk, err := newApp(ctx, flags, true, false)
	if err != nil {
		return err
	}
	defer closeApp(a, lk)
	if err := a.EnsureAuthed(ctx); err != nil {
		return err
	}
	if err := a.Connect(ctx, false, nil); err != nil {
		return err
	}
	rc, ok := a.WA().(interface {
		Raw() (*whatsmeow.Client, error)
	})
	if !ok {
		return fmt.Errorf("live client unavailable in this build")
	}
	cli, err := rc.Raw()
	if err != nil {
		return err
	}
	return fn(ctx, cli)
}

// emit prints v as the standard JSON envelope (--json) or as indented JSON.
func emit(flags *rootFlags, v any) error {
	if flags.asJSON {
		return out.WriteJSON(os.Stdout, v)
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, string(b))
	return nil
}

func parseOnOff(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "on", "true", "1", "yes", "y":
		return true, nil
	case "off", "false", "0", "no", "n":
		return false, nil
	}
	return false, fmt.Errorf("expected on|off, got %q", s)
}
