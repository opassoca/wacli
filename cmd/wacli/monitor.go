package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/openclaw/wacli/internal/store"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// monitorRule is one entry of the rules YAML used by `monitor` and `autoreply`.
type monitorRule struct {
	Name     string   `yaml:"name"`
	Match    string   `yaml:"match"`    // case-insensitive regex on the message text (empty = any)
	Chats    []string `yaml:"chats"`    // restrict to these chat JIDs (empty = any)
	Senders  []string `yaml:"senders"`  // restrict to these sender JIDs (empty = any)
	Groups   *bool    `yaml:"groups"`   // true = only groups, false = only direct chats
	Reply    string   `yaml:"reply"`    // text to send back (autoreply only)
	Exec     string   `yaml:"exec"`     // shell command; env WACLI_CHAT/SENDER/TEXT/ID/RULE
	Cooldown string   `yaml:"cooldown"` // per-chat minimum interval between actions, e.g. 5m

	re       *regexp.Regexp
	cooldown time.Duration
	last     map[string]time.Time
}

type monitorRulesFile struct {
	Rules []*monitorRule `yaml:"rules"`
}

func loadMonitorRules(path string) ([]*monitorRule, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f monitorRulesFile
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("parse rules: %w", err)
	}
	for i, r := range f.Rules {
		if r.Name == "" {
			r.Name = fmt.Sprintf("rule-%d", i+1)
		}
		if r.Match != "" {
			if r.re, err = regexp.Compile("(?i)" + r.Match); err != nil {
				return nil, fmt.Errorf("rule %q: bad match: %w", r.Name, err)
			}
		}
		if r.Cooldown != "" {
			if r.cooldown, err = time.ParseDuration(r.Cooldown); err != nil {
				return nil, fmt.Errorf("rule %q: bad cooldown: %w", r.Name, err)
			}
		}
		r.last = map[string]time.Time{}
	}
	return f.Rules, nil
}

func (r *monitorRule) matches(m store.Message) bool {
	if r.re != nil && !r.re.MatchString(m.Text) {
		return false
	}
	if len(r.Chats) > 0 && !containsStr(r.Chats, m.ChatJID) {
		return false
	}
	if len(r.Senders) > 0 && !containsStr(r.Senders, m.SenderJID) {
		return false
	}
	if r.Groups != nil && *r.Groups != strings.HasSuffix(m.ChatJID, "@g.us") {
		return false
	}
	return true
}

// skipAutoreplyChat blocks automatic replies to status updates, broadcasts and channels.
func skipAutoreplyChat(jid string) bool {
	return jid == "status@broadcast" || strings.HasSuffix(jid, "@broadcast") || strings.HasSuffix(jid, "@newsletter")
}

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func newMonitorCmd(flags *rootFlags) *cobra.Command {
	return newMonitorLikeCmd(flags, "monitor",
		"Stream incoming messages as NDJSON; optional rules run exec hooks",
		"Polls the local store (run `wacli sync --follow` alongside) and prints each new incoming message as one JSON line.\n"+
			"With --rules, matching rules also run their `exec` hook. Replies are never sent by `monitor`.", false)
}

func newAutoreplyCmd(flags *rootFlags) *cobra.Command {
	return newMonitorLikeCmd(flags, "autoreply",
		"Reply automatically to incoming messages matching YAML rules",
		"Like `monitor`, but rules with `reply:` send a quoted text reply through the running `wacli sync --follow` process.\n"+
			"Rules file example:\n  rules:\n    - name: ausente\n      match: \"^(oi|ol[aá])\"\n      groups: false\n      reply: \"Estou ausente, respondo depois.\"\n      cooldown: 1h", true)
}

func newMonitorLikeCmd(flags *rootFlags, use, short, long string, replies bool) *cobra.Command {
	var rulesPath string
	var poll time.Duration
	var since string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  long,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var rules []*monitorRule
			if rulesPath != "" {
				var err error
				if rules, err = loadMonitorRules(rulesPath); err != nil {
					return err
				}
			} else if replies {
				return fmt.Errorf("--rules is required")
			}
			if replies && !dryRun {
				if err := flags.requireWritable(); err != nil {
					return err
				}
			}
			start := time.Now()
			if since != "" {
				d, err := time.ParseDuration(since)
				if err != nil {
					return fmt.Errorf("--since: %w", err)
				}
				start = start.Add(-d)
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			a, lk, err := newApp(ctx, flags, false, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)

			seen := map[string]time.Time{}
			enc := json.NewEncoder(os.Stdout)
			fromMe := false
			tick := time.NewTicker(poll)
			defer tick.Stop()
			for {
				after := start.Add(-time.Second) // ts is second-resolution and filter is strict (>)
				msgs, err := a.DB().ListMessages(store.ListMessagesParams{After: &after, FromMe: &fromMe, Asc: true, Limit: 500})
				if err != nil {
					return err
				}
				for _, m := range msgs {
					key := m.ChatJID + "|" + m.MsgID
					if _, ok := seen[key]; ok {
						continue
					}
					seen[key] = m.Timestamp
					if m.Timestamp.After(start) {
						start = m.Timestamp
					}
					_ = enc.Encode(map[string]any{"chat": m.ChatJID, "chat_name": m.ChatName, "sender": m.SenderJID, "id": m.MsgID, "ts": m.Timestamp, "text": m.Text, "media": m.MediaType})
					if replies && skipAutoreplyChat(m.ChatJID) {
						continue
					}
					for _, r := range rules {
						if !r.matches(m) {
							continue
						}
						if r.cooldown > 0 {
							if t, ok := r.last[m.ChatJID]; ok && time.Since(t) < r.cooldown {
								continue
							}
							r.last[m.ChatJID] = time.Now()
						}
						runMonitorAction(ctx, flags, r, m, replies, dryRun)
					}
				}
				for k, t := range seen {
					if t.Before(start.Add(-time.Minute)) {
						delete(seen, k)
					}
				}
				select {
				case <-ctx.Done():
					return nil
				case <-tick.C:
				}
			}
		},
	}
	cmd.Flags().StringVar(&rulesPath, "rules", "", "YAML rules file")
	cmd.Flags().DurationVar(&poll, "poll", 2*time.Second, "store polling interval")
	cmd.Flags().StringVar(&since, "since", "", "also process messages from this far back (e.g. 10m); default: only new messages")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print what would be done without sending or executing")
	return cmd
}

func runMonitorAction(ctx context.Context, flags *rootFlags, r *monitorRule, m store.Message, replies, dryRun bool) {
	if r.Reply != "" && replies {
		if dryRun {
			fmt.Fprintf(os.Stderr, "[dry-run] %s: reply to %s: %q\n", r.Name, m.ChatJID, r.Reply)
		} else {
			sctx, cancel := withTimeout(ctx, flags)
			_, err := delegateSend(sctx, flags, sendDelegateRequest{Kind: "text", To: m.ChatJID, Message: r.Reply, ReplyTo: m.MsgID, ReplyToSender: m.SenderJID})
			cancel()
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: reply failed: %v\n", r.Name, err)
			}
		}
	}
	if r.Exec != "" {
		if dryRun {
			fmt.Fprintf(os.Stderr, "[dry-run] %s: exec %q\n", r.Name, r.Exec)
			return
		}
		ectx, ecancel := context.WithTimeout(ctx, 30*time.Second)
		defer ecancel()
		c := exec.CommandContext(ectx, "sh", "-c", r.Exec)
		c.Env = append(os.Environ(), "WACLI_RULE="+r.Name, "WACLI_CHAT="+m.ChatJID, "WACLI_SENDER="+m.SenderJID, "WACLI_TEXT="+m.Text, "WACLI_ID="+m.MsgID)
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "%s: exec failed: %v\n", r.Name, err)
		}
	}
}
