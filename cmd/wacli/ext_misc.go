package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// addContactsExt adds QR links, device listing and business message links.
func addContactsExt(cmd *cobra.Command, flags *rootFlags) {
	var revoke bool
	qr := &cobra.Command{
		Use:   "qr",
		Short: "Show your contact QR link (--revoke generates a new one)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, revoke, func(ctx context.Context, cli *whatsmeow.Client) error {
				code, err := cli.GetContactQRLink(ctx, revoke)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"code": code, "url": "https://wa.me/qr/" + code})
			})
		},
	}
	qr.Flags().BoolVar(&revoke, "revoke", false, "revoke the current QR and create a new one")
	cmd.AddCommand(qr)

	cmd.AddCommand(&cobra.Command{
		Use:   "qr-resolve <code|url>",
		Short: "Resolve a contact QR code to a user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			code := args[0][strings.LastIndex(args[0], "/")+1:]
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				t, err := cli.ResolveContactQRLink(ctx, code)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"jid": t.JID.String(), "type": t.Type, "push_name": t.PushName})
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "devices <phone|jid>...",
		Short: "List the linked devices of users (live)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			jids := make([]types.JID, 0, len(args))
			for _, a := range args {
				j, err := wa.ParseUserOrJID(a)
				if err != nil {
					return err
				}
				jids = append(jids, j)
			}
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				d, err := cli.GetUserDevicesContext(ctx, jids)
				if err != nil {
					return err
				}
				return emit(flags, jidStrings(d))
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "bizlink <code|url>",
		Short: "Resolve a wa.me/message business link",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			code := args[0][strings.LastIndex(args[0], "/")+1:]
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				t, err := cli.ResolveBusinessMessageLink(ctx, code)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"jid": t.JID.String(), "push_name": t.PushName, "verified_name": t.VerifiedName, "verified_level": t.VerifiedLevel, "message": t.Message})
			})
		},
	})
}

func newBotsCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "bots", Short: "Meta AI bots"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List available bots (live)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				l, err := cli.GetBotListV2(ctx)
				if err != nil {
					return err
				}
				res := make([]map[string]any, 0, len(l))
				for _, b := range l {
					res = append(res, map[string]any{"jid": b.BotJID.String(), "persona": b.PersonaID})
				}
				return emit(flags, res)
			})
		},
	})
	return cmd
}

func newCallsRejectCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "reject <caller> <call-id>",
		Short: "Reject an incoming call",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			from, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.RejectCall(ctx, from, args[1]); err != nil {
					return fmt.Errorf("reject: %w", err)
				}
				return emit(flags, map[string]any{"caller": from.String(), "call_id": args[1], "rejected": true})
			})
		},
	}
}

func newPresenceSubscribeCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "subscribe <phone|jid>",
		Short: "Subscribe to a contact's online/last-seen presence",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SubscribePresence(ctx, j); err != nil {
					return err
				}
				return emit(flags, map[string]any{"subscribed": j.String()})
			})
		},
	}
}

func newStickersCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "stickers", Short: "Sticker packs"}
	cmd.AddCommand(&cobra.Command{
		Use:   "pack <pack-id>",
		Short: "Fetch sticker pack metadata (live)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				p, err := cli.FetchStickerPack(ctx, args[0])
				if err != nil {
					return err
				}
				return emit(flags, p)
			})
		},
	})
	return cmd
}

func newOrdersCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "orders", Short: "WhatsApp Business orders"}
	cmd.AddCommand(&cobra.Command{
		Use:   "get <order-id> <token>",
		Short: "Fetch order details from an order message (live)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				o, err := cli.GetOrderDetails(ctx, args[0], args[1])
				if err != nil {
					return err
				}
				return emit(flags, o)
			})
		},
	})
	return cmd
}
