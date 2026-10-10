package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// warnIf reports non-fatal errors (e.g. group cache refresh) instead of dropping them silently.
func warnIf(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: %v\n", err)
	}
}

func newStarCmd(flags *rootFlags, star bool) *cobra.Command {
	use, short := "unstar <chat> <msg-id>", "Unstar a message"
	if star {
		use, short = "star <chat> <msg-id>", "Star a message"
	}
	var fromMe bool
	var sender string
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			chat, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			snd := chat
			if sender != "" {
				if snd, err = wa.ParseUserOrJID(sender); err != nil {
					return err
				}
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SendAppState(ctx, appstate.BuildStar(chat, snd, args[1], fromMe, star)); err != nil {
					return err
				}
				return emit(flags, map[string]any{"chat": chat.String(), "id": args[1], "starred": star})
			})
		},
	}
	cmd.Flags().BoolVar(&fromMe, "from-me", false, "the message was sent by you")
	cmd.Flags().StringVar(&sender, "sender", "", "sender JID (needed for other people's messages in groups)")
	return cmd
}

func newLabelsCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "labels", Short: "WhatsApp Business labels (app state)"}
	var color int
	create := &cobra.Command{
		Use:   "create <label-id> <name>",
		Short: "Create or rename a label",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SendAppState(ctx, appstate.BuildLabelEdit(args[0], args[1], int32(color), false)); err != nil {
					return err
				}
				return emit(flags, map[string]any{"id": args[0], "name": args[1], "color": color})
			})
		},
	}
	create.Flags().IntVar(&color, "color", 0, "label color index")
	cmd.AddCommand(create)
	cmd.AddCommand(&cobra.Command{
		Use:   "delete <label-id>",
		Short: "Delete a label",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SendAppState(ctx, appstate.BuildLabelEdit(args[0], "", 0, true)); err != nil {
					return err
				}
				return emit(flags, map[string]any{"id": args[0], "deleted": true})
			})
		},
	})
	var remove bool
	chat := &cobra.Command{
		Use:   "chat <chat> <label-id>",
		Short: "Apply (or --remove) a label on a chat",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SendAppState(ctx, appstate.BuildLabelChat(j, args[1], !remove)); err != nil {
					return err
				}
				return emit(flags, map[string]any{"chat": j.String(), "label": args[1], "labeled": !remove})
			})
		},
	}
	chat.Flags().BoolVar(&remove, "remove", false, "remove the label instead")
	cmd.AddCommand(chat)
	var removeMsg bool
	msg := &cobra.Command{
		Use:   "message <chat> <msg-id> <label-id>",
		Short: "Apply (or --remove) a label on a message",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SendAppState(ctx, appstate.BuildLabelMessage(j, args[2], args[1], !removeMsg)); err != nil {
					return err
				}
				return emit(flags, map[string]any{"chat": j.String(), "id": args[1], "label": args[2], "labeled": !removeMsg})
			})
		},
	}
	msg.Flags().BoolVar(&removeMsg, "remove", false, "remove the label instead")
	cmd.AddCommand(msg)
	return cmd
}

// addSendExt adds message kinds that wacli could not send yet: contact card, event, pin.
// They send directly (need the store lock: stop `sync --follow` first).
func addSendExt(cmd *cobra.Command, flags *rootFlags) {
	var cname, cphone string
	contact := &cobra.Command{
		Use:   "contact <to> --name N --phone +55...",
		Short: "Send a contact card",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			to, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			digits := strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return r
				}
				return -1
			}, cphone)
			if cname == "" || digits == "" {
				return fmt.Errorf("--name and --phone are required")
			}
			vcard := "BEGIN:VCARD\nVERSION:3.0\nN:;" + cname + ";;;\nFN:" + cname + "\nTEL;type=CELL;waid=" + digits + ":+" + digits + "\nEND:VCARD"
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				resp, err := cli.SendMessage(ctx, to, &waE2E.Message{ContactMessage: &waE2E.ContactMessage{DisplayName: proto.String(cname), Vcard: proto.String(vcard)}})
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"to": to.String(), "id": resp.ID})
			})
		},
	}
	contact.Flags().StringVar(&cname, "name", "", "contact display name")
	contact.Flags().StringVar(&cphone, "phone", "", "contact phone number")
	cmd.AddCommand(contact)

	var ename, edesc, estart, eend, eloc string
	event := &cobra.Command{
		Use:   "event <to> --name N --start RFC3339",
		Short: "Send a calendar event message",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			to, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			st, err := time.Parse(time.RFC3339, estart)
			if err != nil {
				return fmt.Errorf("--start: %w", err)
			}
			ev := &waE2E.EventMessage{Name: proto.String(ename), Description: proto.String(edesc), StartTime: proto.Int64(st.Unix())}
			if eend != "" {
				et, err := time.Parse(time.RFC3339, eend)
				if err != nil {
					return fmt.Errorf("--end: %w", err)
				}
				ev.EndTime = proto.Int64(et.Unix())
			}
			if eloc != "" {
				ev.Location = &waE2E.LocationMessage{Name: proto.String(eloc)}
			}
			secret := make([]byte, 32)
			if _, err := rand.Read(secret); err != nil {
				return err
			}
			msg := &waE2E.Message{EventMessage: ev, MessageContextInfo: &waE2E.MessageContextInfo{MessageSecret: secret}}
			if ename == "" {
				return fmt.Errorf("--name is required")
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				resp, err := cli.SendMessage(ctx, to, msg)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"to": to.String(), "id": resp.ID})
			})
		},
	}
	event.Flags().StringVar(&ename, "name", "", "event title")
	event.Flags().StringVar(&edesc, "description", "", "event description")
	event.Flags().StringVar(&estart, "start", "", "start time (RFC3339)")
	event.Flags().StringVar(&eend, "end", "", "end time (RFC3339)")
	event.Flags().StringVar(&eloc, "location", "", "location name")
	cmd.AddCommand(event)

	var unpin, pinFromMe bool
	var pinFor, pinSender string
	pin := &cobra.Command{
		Use:   "pin <chat> <msg-id>",
		Short: "Pin (or --unpin) a message in a chat for everyone",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			chat, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			var secs uint32
			switch pinFor {
			case "24h":
				secs = 86400
			case "7d":
				secs = 7 * 86400
			case "30d":
				secs = 30 * 86400
			default:
				return fmt.Errorf("--for must be 24h, 7d or 30d")
			}
			key := &waCommon.MessageKey{RemoteJID: proto.String(chat.String()), FromMe: proto.Bool(pinFromMe), ID: proto.String(args[1])}
			if pinSender != "" {
				key.Participant = proto.String(pinSender)
			}
			typ := waE2E.PinInChatMessage_PIN_FOR_ALL
			if unpin {
				typ = waE2E.PinInChatMessage_UNPIN_FOR_ALL
			}
			msg := &waE2E.Message{
				PinInChatMessage:   &waE2E.PinInChatMessage{Key: key, Type: typ.Enum(), SenderTimestampMS: proto.Int64(time.Now().UnixMilli())},
				MessageContextInfo: &waE2E.MessageContextInfo{MessageAddOnDurationInSecs: proto.Uint32(secs)},
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				resp, err := cli.SendMessage(ctx, chat, msg)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"chat": chat.String(), "target": args[1], "pinned": !unpin, "id": resp.ID})
			})
		},
	}
	pin.Flags().BoolVar(&unpin, "unpin", false, "unpin instead")
	pin.Flags().BoolVar(&pinFromMe, "from-me", false, "the pinned message was sent by you")
	pin.Flags().StringVar(&pinSender, "sender", "", "sender JID of the pinned message (groups)")
	pin.Flags().StringVar(&pinFor, "for", "7d", "pin duration: 24h, 7d or 30d")
	cmd.AddCommand(pin)
}

// addMoreExt adds the remaining whatsmeow reads: community members, channel updates/live, push config.
func addGroupsMore(cmd *cobra.Command, flags *rootFlags) {
	cmd.AddCommand(&cobra.Command{
		Use:   "community-members <community>",
		Short: "List all participants across a community's linked groups (live)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				l, err := cli.GetLinkedGroupsParticipants(ctx, c)
				if err != nil {
					return err
				}
				return emit(flags, jidStrings(l))
			})
		},
	})
}

func addChannelsMore(cmd *cobra.Command, flags *rootFlags) {
	var count int
	var since time.Duration
	upd := &cobra.Command{
		Use:   "updates <channel>",
		Short: "Fetch view/reaction counters for recent posts (live)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			p := &whatsmeow.GetNewsletterUpdatesParams{Count: count}
			if since > 0 {
				p.Since = time.Now().Add(-since)
			}
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				l, err := cli.GetNewsletterMessageUpdates(ctx, j, p)
				if err != nil {
					return err
				}
				res := make([]map[string]any, 0, len(l))
				for _, m := range l {
					res = append(res, map[string]any{"server_id": m.MessageServerID, "id": m.MessageID, "views": m.ViewsCount, "reactions": m.ReactionCounts})
				}
				return emit(flags, res)
			})
		},
	}
	upd.Flags().IntVar(&count, "count", 20, "number of posts")
	upd.Flags().DurationVar(&since, "since", 0, "only updates newer than this (e.g. 24h)")
	cmd.AddCommand(upd)
	cmd.AddCommand(&cobra.Command{
		Use:   "live <channel>",
		Short: "Subscribe to live updates of a channel; prints how long the subscription lasts",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				d, err := cli.NewsletterSubscribeLiveUpdates(ctx, j)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"channel": j.String(), "duration": d.String(), "seconds": strconv.Itoa(int(d.Seconds()))})
			})
		},
	})
}
