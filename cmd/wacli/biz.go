package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

func textNode(tag, text string) waBinary.Node { return waBinary.Node{Tag: tag, Content: text} }

// newBizCmd exposes the w:biz:catalog namespace (found in the APK; request shapes follow Baileys).
func newBizCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "biz", Short: "WhatsApp Business catalog (experimental, w:biz:catalog)"}
	var limit int
	catalog := &cobra.Command{
		Use:   "catalog <business>",
		Short: "List a business's catalog products (raw node output)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			node := waBinary.Node{Tag: "product_catalog", Attrs: waBinary.Attrs{"jid": j.String(), "allow_shop_source": "true"},
				Content: []waBinary.Node{textNode("limit", strconv.Itoa(limit)), textNode("width", "100"), textNode("height", "100")}}
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				res, err := sendRawIQ(ctx, cli, "w:biz:catalog", "get", types.ServerJID, []waBinary.Node{node})
				if err != nil {
					return err
				}
				return emit(flags, res)
			})
		},
	}
	catalog.Flags().IntVar(&limit, "limit", 20, "max products")
	cmd.AddCommand(catalog)
	collections := &cobra.Command{
		Use:   "collections <business>",
		Short: "List a business's catalog collections (raw node output)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			node := waBinary.Node{Tag: "collections", Attrs: waBinary.Attrs{"biz_jid": j.String()},
				Content: []waBinary.Node{textNode("collection_limit", "51"), textNode("item_limit", "51"), textNode("width", "100"), textNode("height", "100")}}
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				res, err := sendRawIQ(ctx, cli, "w:biz:catalog", "get", types.ServerJID, []waBinary.Node{node})
				if err != nil {
					return err
				}
				return emit(flags, res)
			})
		},
	}
	cmd.AddCommand(collections)
	var unset bool
	feedback := &cobra.Command{
		Use:   "feedback <business> <interested|no_preference|not_interested>",
		Short: "Set business message preference feedback (w:biz:msg_feedback)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			node, err := buildBizFeedbackNode(j, args[1], unset)
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				res, err := sendRawIQ(ctx, cli, "w:biz:msg_feedback", "set", types.ServerJID, []waBinary.Node{node})
				if err != nil {
					return err
				}
				return emit(flags, res)
			})
		},
	}
	feedback.Flags().BoolVar(&unset, "unset", false, "send action=unset_preference instead of set_preference")
	cmd.AddCommand(feedback)
	return cmd
}

func buildBizFeedbackNode(j types.JID, pref string, unset bool) (waBinary.Node, error) {
	switch pref {
	case "interested", "no_preference", "not_interested":
	default:
		return waBinary.Node{}, fmt.Errorf("feedback must be interested, no_preference, or not_interested")
	}
	action := "set_preference"
	if unset {
		action = "unset_preference"
	}
	return waBinary.Node{
		Tag: "user_feedback",
		Attrs: waBinary.Attrs{
			"jid":      j.ToNonAD().String(),
			"action":   action,
			"feedback": pref,
		},
	}, nil
}
