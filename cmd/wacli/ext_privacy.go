package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func parseDisappear(s string) (time.Duration, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || s == "off" || s == "0" {
		return 0, nil
	}
	if strings.HasSuffix(s, "d") {
		n, err := strconv.Atoi(strings.TrimSuffix(s, "d"))
		if err != nil {
			return 0, err
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}
	return time.ParseDuration(s)
}

func newPrivacyCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "privacy", Short: "Read and change WhatsApp privacy settings"}
	cmd.AddCommand(&cobra.Command{
		Use:   "get",
		Short: "Show privacy settings (live)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				s, err := cli.TryFetchPrivacySettings(ctx, true)
				if err != nil {
					return err
				}
				return emit(flags, s)
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "set <name> <value>",
		Short: "Change a setting",
		Long: "Names: groupadd last status profile readreceipts online calladd messages defense stickers\n" +
			"Values: all contacts contact_blacklist contact_allowlist none match_last_seen known on_standard off",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				s, err := cli.SetPrivacySetting(ctx, types.PrivacySettingType(args[0]), types.PrivacySetting(args[1]))
				if err != nil {
					return err
				}
				return emit(flags, s)
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show who can see your status updates (live)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				l, err := cli.GetStatusPrivacy(ctx)
				if err != nil {
					return err
				}
				res := make([]map[string]any, 0, len(l))
				for _, p := range l {
					res = append(res, map[string]any{"type": p.Type, "default": p.IsDefault, "list": jidStrings(p.List)})
				}
				return emit(flags, res)
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "disappearing <off|24h|7d|90d>",
		Short: "Default disappearing-messages timer for new chats",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := parseDisappear(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SetDefaultDisappearingTimer(ctx, d); err != nil {
					return err
				}
				return emit(flags, map[string]any{"default_timer": d.String()})
			})
		},
	})
	return cmd
}

func newDisappearCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "disappear <chat> <off|24h|7d|90d>",
		Short: "Set the disappearing-messages timer of one chat or group",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			jid, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			d, err := parseDisappear(args[1])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SetDisappearingTimer(ctx, jid, d, time.Time{}); err != nil {
					return fmt.Errorf("disappear: %w", err)
				}
				return emit(flags, map[string]any{"chat": jid.String(), "timer": d.String()})
			})
		},
	}
}
