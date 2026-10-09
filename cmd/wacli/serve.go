package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/openclaw/wacli/internal/app"
	"github.com/openclaw/wacli/internal/store"
	"github.com/spf13/cobra"
)

func newServeCmd(flags *rootFlags) *cobra.Command {
	var listen, token string
	var allowRemote bool
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Local REST API over the store (chats, messages, search) plus POST /send",
		Long: "Endpoints (Authorization: Bearer <token> or X-Token):\n" +
			"  GET  /health\n  GET  /chats?q=&limit=\n  GET  /messages?chat=<jid>&limit=&after=<rfc3339>\n" +
			"  GET  /search?q=&chat=&limit=\n  POST /send {\"to\":\"...\",\"message\":\"...\"}  (needs `wacli sync --follow` running)\n" +
			"Binds to loopback only unless --allow-remote.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if token == "" {
				token = os.Getenv("WACLI_SERVE_TOKEN")
			}
			if token == "" {
				return fmt.Errorf("--token or WACLI_SERVE_TOKEN is required")
			}
			host, _, err := net.SplitHostPort(listen)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); !allowRemote && (host != "localhost" && (ip == nil || !ip.IsLoopback())) {
				return fmt.Errorf("refusing non-loopback --listen %q without --allow-remote", listen)
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			a, lk, err := newApp(ctx, flags, false, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)

			srv := &http.Server{Addr: listen, Handler: serveMux(flags, a, token), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute}
			go func() {
				<-ctx.Done()
				sctx, c := context.WithTimeout(context.Background(), 5*time.Second)
				defer c()
				_ = srv.Shutdown(sctx)
			}()
			fmt.Fprintf(os.Stderr, "wacli serve listening on http://%s\n", listen)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&listen, "listen", "127.0.0.1:8088", "listen address")
	cmd.Flags().StringVar(&token, "token", "", "API token (or WACLI_SERVE_TOKEN)")
	cmd.Flags().BoolVar(&allowRemote, "allow-remote", false, "allow binding to non-loopback addresses")
	return cmd
}

func serveMux(flags *rootFlags, a *app.App, token string) http.Handler {
	writeJSON := func(w http.ResponseWriter, code int, v any) {
		if rv := reflect.ValueOf(v); rv.Kind() == reflect.Slice && rv.IsNil() {
			v = []any{}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, err error) {
		writeJSON(w, code, map[string]string{"error": err.Error()})
	}
	limitOf := func(r *http.Request, def int) int {
		if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 1000 {
			return n
		}
		return def
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		n, _ := a.DB().CountMessages()
		c, _ := a.DB().CountChats()
		writeJSON(w, 200, map[string]any{"ok": true, "messages": n, "chats": c})
	})
	mux.HandleFunc("/chats", func(w http.ResponseWriter, r *http.Request) {
		chats, err := a.DB().ListChats(r.URL.Query().Get("q"), limitOf(r, 50))
		if err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, 200, chats)
	})
	mux.HandleFunc("/messages", func(w http.ResponseWriter, r *http.Request) {
		p := store.ListMessagesParams{ChatJID: r.URL.Query().Get("chat"), Limit: limitOf(r, 50)}
		if s := r.URL.Query().Get("after"); s != "" {
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				fail(w, 400, fmt.Errorf("after: %w", err))
				return
			}
			p.After = &t
		}
		msgs, err := a.DB().ListMessages(p)
		if err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, 200, msgs)
	})
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		msgs, err := a.DB().SearchMessages(store.SearchMessagesParams{Query: r.URL.Query().Get("q"), ChatJID: r.URL.Query().Get("chat"), Limit: limitOf(r, 50)})
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, 200, msgs)
	})
	mux.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			fail(w, 405, fmt.Errorf("POST only"))
			return
		}
		if err := flags.requireWritable(); err != nil {
			fail(w, 403, err)
			return
		}
		var body struct {
			To      string `json:"to"`
			Message string `json:"message"`
			ReplyTo string `json:"reply_to"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil || body.To == "" || body.Message == "" {
			fail(w, 400, fmt.Errorf("need JSON {to, message}"))
			return
		}
		ctx, cancel := withTimeout(r.Context(), flags)
		defer cancel()
		resp, err := delegateSend(ctx, flags, sendDelegateRequest{Kind: "text", To: body.To, Message: body.Message, ReplyTo: body.ReplyTo})
		if err != nil {
			fail(w, 502, fmt.Errorf("send (needs `wacli sync --follow` running): %w", err))
			return
		}
		writeJSON(w, 200, resp)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if got == "" {
			got = r.Header.Get("X-Token")
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			fail(w, 401, fmt.Errorf("unauthorized"))
			return
		}
		mux.ServeHTTP(w, r)
	})
}
