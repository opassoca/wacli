package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/openclaw/wacli/internal/out"
	"github.com/openclaw/wacli/internal/store"
	"github.com/spf13/cobra"
)

var mediaSyncUnsafe = regexp.MustCompile(`[^\p{L}\p{N}._@+-]+`)

func newMediaSyncCmd(flags *rootFlags) *cobra.Command {
	var dest, mediaType, since, rclone string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Copy downloaded media into a folder (chat/type/file) and optionally push it with rclone",
		Long: "Copies already-downloaded media (see `sync --download-media` / `media backfill`) into --to as <chat>/<type>/<file>.\n" +
			"Existing files are skipped. With --rclone REMOTE:path the folder is then pushed with `rclone copy`\n" +
			"(S3, Cloudflare R2, Drive, SFTP... anything rclone supports).",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if dest == "" {
				return fmt.Errorf("--to is required")
			}
			ctx, cancel := withTimeout(context.Background(), flags)
			defer cancel()
			a, lk, err := newApp(ctx, flags, false, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)

			p := store.ListMessagesParams{Limit: 5000}
			if since != "" {
				d, err := time.ParseDuration(since)
				if err != nil {
					return fmt.Errorf("--since: %w", err)
				}
				t := time.Now().Add(-d)
				p.After = &t
			}
			// Page through the store newest-first, keeping only messages with media on disk.
			var msgs []store.Message
			seenMsg := map[string]bool{}
			for {
				page, err := a.DB().ListMessages(p)
				if err != nil {
					return err
				}
				for _, m := range page {
					k := m.ChatJID + "|" + m.MsgID
					if seenMsg[k] || m.LocalPath == "" || m.MediaType == "" {
						continue
					}
					seenMsg[k] = true
					msgs = append(msgs, m)
				}
				if len(page) < p.Limit {
					break
				}
				// ts filter is strict (<) at second resolution: overlap by 1s, dedupe above.
				before := page[len(page)-1].Timestamp.Add(time.Second)
				if p.Before != nil && !before.Before(*p.Before) {
					break
				}
				p.Before = &before
			}
			var copied, skipped, missing int
			for _, m := range msgs {
				if m.LocalPath == "" || m.MediaType == "" {
					continue
				}
				if mediaType != "" && !strings.EqualFold(m.MediaType, mediaType) {
					continue
				}
				src := m.LocalPath
				if !filepath.IsAbs(src) {
					src = filepath.Join(a.StoreDir(), src)
				}
				if _, err := os.Stat(src); err != nil {
					missing++
					continue
				}
				chat := safeMediaName(m.ChatJID)
				if m.ChatName != "" {
					chat = safeMediaName(m.ChatName) + "_" + chat
				}
				dir := filepath.Join(dest, chat, safeMediaName(strings.ToLower(m.MediaType)))
				dst := filepath.Join(dir, safeMediaName(m.MsgID)+"_"+filepath.Base(src))
				if _, err := os.Stat(dst); err == nil {
					skipped++
					continue
				}
				if dryRun {
					fmt.Fprintf(os.Stderr, "[dry-run] %s -> %s\n", src, dst)
					copied++
					continue
				}
				if err := os.MkdirAll(dir, 0o700); err != nil {
					return err
				}
				if err := copyMediaFile(src, dst); err != nil {
					return err
				}
				copied++
			}
			if rclone != "" && !dryRun {
				c := exec.CommandContext(ctx, "rclone", "copy", dest, rclone, "--progress")
				c.Stdout, c.Stderr = os.Stderr, os.Stderr
				if err := c.Run(); err != nil {
					return fmt.Errorf("rclone: %w", err)
				}
			}
			res := map[string]any{"copied": copied, "skipped": skipped, "missing_on_disk": missing, "dest": dest, "rclone": rclone}
			if flags.asJSON {
				return out.WriteJSON(os.Stdout, res)
			}
			fmt.Fprintf(os.Stdout, "copied=%d skipped=%d missing_on_disk=%d dest=%s\n", copied, skipped, missing, dest)
			return nil
		},
	}
	cmd.Flags().StringVar(&dest, "to", "", "destination folder")
	cmd.Flags().StringVar(&mediaType, "type", "", "only this media type (image, video, audio, document, sticker)")
	cmd.Flags().StringVar(&since, "since", "", "only media newer than this duration (e.g. 168h)")
	cmd.Flags().StringVar(&rclone, "rclone", "", "after copying, push --to with `rclone copy` to REMOTE:path")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be copied")
	return cmd
}

// safeMediaName makes a single path component: no separators, no leading dots (".." escapes --to).
func safeMediaName(s string) string {
	s = strings.Trim(mediaSyncUnsafe.ReplaceAllString(s, "_"), ".")
	if s == "" {
		return "_"
	}
	return s
}

func copyMediaFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".part"
	o, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(o, in); err != nil {
		o.Close()
		os.Remove(tmp)
		return err
	}
	if err := o.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
