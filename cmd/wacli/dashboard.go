package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/openclaw/wacli/internal/store"
	"github.com/spf13/cobra"
)

func newDashboardCmd(flags *rootFlags) *cobra.Command {
	var refresh time.Duration
	var lines int
	var once bool
	cmd := &cobra.Command{
		Use:   "dashboard",
		Short: "Live terminal dashboard: store stats and the latest messages",
		Long:  "Read-only live view of the local store (run `wacli sync --follow` alongside). Ctrl+C exits.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			a, lk, err := newApp(ctx, flags, false, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)
			dbPath := filepath.Join(a.StoreDir(), "wacli.db")
			for {
				render(a.DB(), dbPath, lines, !once)
				if once {
					return nil
				}
				select {
				case <-ctx.Done():
					fmt.Print("\x1b[?25h\n")
					return nil
				case <-time.After(refresh):
				}
			}
		},
	}
	cmd.Flags().DurationVar(&refresh, "refresh", 2*time.Second, "refresh interval")
	cmd.Flags().IntVar(&lines, "lines", 15, "number of recent messages shown")
	cmd.Flags().BoolVar(&once, "once", false, "print one frame and exit")
	return cmd
}

// cleanTerm strips control characters so remote-controlled text cannot inject terminal escapes.
func cleanTerm(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || (r >= 0x80 && r < 0xa0) {
			return ' '
		}
		return r
	}, s)
}

func render(db *store.DB, dbPath string, lines int, clear bool) {
	var b strings.Builder
	if clear {
		b.WriteString("\x1b[2J\x1b[H\x1b[?25l")
	}
	msgs, _ := db.CountMessages()
	chats, _ := db.CountChats()
	groups, _ := db.CountGroups()
	var size int64
	for _, suf := range []string{"", "-wal"} {
		if st, err := os.Stat(dbPath + suf); err == nil {
			size += st.Size()
		}
	}
	fmt.Fprintf(&b, "\x1b[1mwacli dashboard\x1b[0m  %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "messages \x1b[36m%d\x1b[0m   chats \x1b[36m%d\x1b[0m   groups \x1b[36m%d\x1b[0m   db \x1b[36m%.1f MB\x1b[0m\n", msgs, chats, groups, float64(size)/1048576)
	b.WriteString(strings.Repeat("-", 60) + "\n")
	recent, err := db.ListMessages(store.ListMessagesParams{Limit: lines})
	if err != nil {
		fmt.Fprintf(&b, "error: %v\n", err)
	}
	for i := len(recent) - 1; i >= 0; i-- {
		m := recent[i]
		who := m.SenderName
		if who == "" {
			who = m.SenderJID
		}
		dir := "<-"
		if m.FromMe {
			dir = "->"
			who = "me"
		}
		chat := m.ChatName
		if chat == "" {
			chat = m.ChatJID
		}
		text := m.DisplayText
		if text == "" {
			text = m.Text
		}
		if text == "" && m.MediaType != "" {
			text = "[" + m.MediaType + "]"
		}
		text = cleanTerm(text)
		chat = cleanTerm(chat)
		who = cleanTerm(who)
		if r := []rune(text); len(r) > 60 {
			text = string(r[:60]) + "…"
		}
		fmt.Fprintf(&b, "%s %s %-18.18s %s %-12.12s %s\n", m.Timestamp.Local().Format("15:04:05"), dir, chat, "|", who, text)
	}
	fmt.Print(b.String())
}
