package main

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

func newsletterText(m *waE2E.Message) string {
	switch {
	case m.GetConversation() != "":
		return m.GetConversation()
	case m.GetExtendedTextMessage().GetText() != "":
		return m.GetExtendedTextMessage().GetText()
	case m.GetImageMessage().GetCaption() != "":
		return m.GetImageMessage().GetCaption()
	case m.GetVideoMessage().GetCaption() != "":
		return m.GetVideoMessage().GetCaption()
	}
	return ""
}

func serverIDs(args []string) ([]types.MessageServerID, error) {
	ids := make([]types.MessageServerID, 0, len(args))
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil {
			return nil, fmt.Errorf("server id %q: %w", a, err)
		}
		ids = append(ids, n)
	}
	return ids, nil
}

// addChannelsExt adds channel (newsletter) features beyond follow/unfollow.
func addChannelsExt(cmd *cobra.Command, flags *rootFlags) {
	var desc string
	create := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a channel",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				md, err := cli.CreateNewsletter(ctx, whatsmeow.CreateNewsletterParams{Name: args[0], Description: desc})
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"jid": md.ID.String(), "name": md.ThreadMeta.Name.Text, "invite": md.ThreadMeta.InviteCode})
			})
		},
	}
	create.Flags().StringVar(&desc, "description", "", "channel description")
	cmd.AddCommand(create)

	for _, mute := range []bool{true, false} {
		mute := mute
		use, short := "unmute <channel>", "Unmute a channel"
		if mute {
			use, short = "mute <channel>", "Mute a channel"
		}
		cmd.AddCommand(&cobra.Command{
			Use:   use,
			Short: short,
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				j, err := wa.ParseUserOrJID(args[0])
				if err != nil {
					return err
				}
				return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
					if err := cli.NewsletterToggleMute(ctx, j, mute); err != nil {
						return err
					}
					return emit(flags, map[string]any{"channel": j.String(), "muted": mute})
				})
			},
		})
	}

	var count, before int
	msgs := &cobra.Command{
		Use:   "messages <channel>",
		Short: "Fetch recent channel posts (live)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				l, err := cli.GetNewsletterMessages(ctx, j, &whatsmeow.GetNewsletterMessagesParams{Count: count, Before: before})
				if err != nil {
					return err
				}
				res := make([]map[string]any, 0, len(l))
				for _, m := range l {
					res = append(res, map[string]any{"server_id": m.MessageServerID, "id": m.MessageID, "ts": m.Timestamp, "views": m.ViewsCount, "reactions": m.ReactionCounts, "text": newsletterText(m.Message)})
				}
				return emit(flags, res)
			})
		},
	}
	msgs.Flags().IntVar(&count, "count", 20, "number of posts")
	msgs.Flags().IntVar(&before, "before", 0, "only posts before this server id")
	cmd.AddCommand(msgs)

	cmd.AddCommand(&cobra.Command{
		Use:   "react <channel> <server-id> <emoji|''>",
		Short: "React to a channel post (empty emoji removes the reaction)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			ids, err := serverIDs(args[1:2])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.NewsletterSendReaction(ctx, j, ids[0], args[2], ""); err != nil {
					return err
				}
				return emit(flags, map[string]any{"channel": j.String(), "server_id": ids[0], "reaction": args[2]})
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "viewed <channel> <server-id>...",
		Short: "Mark channel posts as viewed (bumps the view counter)",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			ids, err := serverIDs(args[1:])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.NewsletterMarkViewed(ctx, j, ids); err != nil {
					return err
				}
				fmt.Fprintln(os.Stderr, "ok")
				return emit(flags, map[string]any{"channel": j.String(), "viewed": ids})
			})
		},
	})
}
