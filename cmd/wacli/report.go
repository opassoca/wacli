package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/openclaw/wacli/internal/store"
	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

// knownSpamFlows lists the spam_flow values validated by X/C0782Vjv in com.whatsapp 2.26.49.1.
var knownSpamFlows = []string{
	"1_1_old_spam_banner_block",
	"1_1_spam_banner_block",
	"1_1_spam_banner_report",
	"account_info",
	"account_info_block",
	"account_info_report",
	"account_info_report_as_guest_user",
	"album_media_menu_report",
	"biz_account_info_block",
	"biz_block_header_chat",
	"biz_block_list",
	"biz_call_log_block",
	"biz_overflow_menu_block",
	"biz_spam_banner_block",
	"block_dialog",
	"block_header_chat",
	"call_detail_overflow_report",
	"call_detail_safety_tools_block",
	"call_detail_safety_tools_report",
	"call_history_likely_spam_intervention_block",
	"call_info_likely_spam_education_block",
	"call_log",
	"call_log_block",
	"call_spam_dialog_block",
	"call_spam_dialog_report",
	"channel_status_report",
	"chat",
	"chat_fmx_card_block",
	"chat_fmx_card_block_server_flagged_suspicious",
	"chat_fmx_card_block_suspicious",
	"chat_fmx_card_report_as_guest_user",
	"chat_fmx_card_safety_tools_block",
	"chat_fmx_card_safety_tools_block_suspicious",
	"chat_fmx_card_safety_tools_report",
	"chat_fmx_card_safety_tools_report_suspicious",
	"chat_fmx_card_v2_block",
	"chat_fmx_card_v2_block_suspicious",
	"chat_list_block",
	"chat_list_context_menu_block",
	"chat_list_noinsub_block",
	"chat_list_swipe_delete_block_upsell",
	"chat_list_swipe_delete_report_upsell",
	"chat_theme_screen_overflow_menu_report",
	"comment_actions_bottom_sheet",
	"community_announcement_group_suspicious_banner_exit_dialog",
	"community_home",
	"community_home_suspicious_banner_exit_dialog",
	"dependant_chat_request_banner_decline_report_upsell",
	"dependant_unknown_conversation_trust_signals_block",
	"ent_client",
	"event_home_report",
	"event_info_report",
	"extension_menu_report",
	"feedback_not_interested_block",
	"frx",
	"group_chatlist_leave_report_upsell",
	"group_chatlist_swipe_leave_report_upsell",
	"group_fmx_card_leave",
	"group_fmx_card_leave_non_suspicious",
	"group_info",
	"group_info_leave_report_upsell",
	"group_info_report",
	"group_overflow_menu_leave_report_upsell",
	"group_safety_check_bottom_sheet",
	"group_spam_banner_exit",
	"group_spam_banner_exit_group_history",
	"group_spam_banner_report",
	"guest_call_participant_report",
	"guest_call_report",
	"iab_menu_report",
	"left_group_spam_banner_report",
	"media_viewer",
	"message_menu",
	"missed_call_notification_block",
	"newsletter_info_report",
	"newsletter_question_response_report",
	"notification_block",
	"odml_scam_alert_blocked_composer_block",
	"odml_scam_alert_bottom_sheet_block",
	"odml_scam_alert_bottom_sheet_trust",
	"odml_scam_alert_fmx_card_block",
	"odml_scam_alert_fmx_card_trust",
	"odml_scam_alert_group_banner_exit",
	"odml_scam_alert_group_banner_trust",
	"odml_scam_alert_group_blocker_exit",
	"odml_scam_alert_group_card_exit",
	"odml_scam_alert_group_card_trust",
	"odml_scam_alert_suspicious_banner_block",
	"odml_scam_alert_suspicious_banner_trust",
	"one_to_one_spam_banner_block_server_flagged_suspicious",
	"overflow_menu",
	"overflow_menu_block",
	"overflow_menu_community_report",
	"overflow_menu_report",
	"payment_transaction_report",
	"post_spam_call_feedback_inside_app_block",
	"post_spam_call_feedback_outside_app_block",
	"status_post_report",
	"status_question_answer",
	"triggered_block",
	"trust_question_bottomsheet_block_server_flagged_suspicious",
	"user_controls_stop_block",
	"user_initiated_chat_fmx_card_safety_tools_block",
	"user_initiated_chat_fmx_card_safety_tools_report",
	"user_initiated_chat_suspicious_banner_block",
	"user_initiated_chat_suspicious_banner_safety_tools_block",
	"user_initiated_chat_suspicious_banner_safety_tools_report",
	"view_once_viewer",
	"wamo_channel_report",
}

func isValidSpamFlow(flow string) bool {
	return slices.Contains(knownSpamFlows, flow)
}

func reportRawMediaType(mediaType string) string {
	switch strings.ToLower(strings.TrimSpace(mediaType)) {
	case "image", "video", "audio", "document", "sticker", "gif", "ptt", "ptv", "vcard", "location", "livelocation", "url", "order", "catalog":
		return strings.ToLower(strings.TrimSpace(mediaType))
	case "live_location":
		return "livelocation"
	case "contact", "contacts":
		return "vcard"
	default:
		return ""
	}
}

func buildSpamMessageNode(m store.Message, fallbackFrom types.JID) waBinary.Node {
	from := strings.TrimSpace(m.SenderJID)
	if from == "" && !m.FromMe && !fallbackFrom.IsEmpty() {
		from = fallbackFrom.String()
	}
	attrs := waBinary.Attrs{
		"id": m.MsgID,
	}
	if !m.Timestamp.IsZero() && m.Timestamp.Unix() > 0 {
		attrs["t"] = strconv.FormatInt(m.Timestamp.Unix(), 10)
	}
	if from != "" {
		attrs["from"] = from
	}
	mt := reportRawMediaType(m.MediaType)
	rawAttrs := waBinary.Attrs{"v": "7"}
	if mt != "" {
		attrs["type"] = "media"
		rawAttrs["mediatype"] = mt
	} else {
		attrs["type"] = "text"
	}
	body := strings.TrimSpace(m.Text)
	if body == "" {
		body = strings.TrimSpace(m.MediaCaption)
	}
	var children []waBinary.Node
	if body != "" || mt != "" {
		rawNode := waBinary.Node{Tag: "raw", Attrs: rawAttrs}
		if body != "" {
			rawNode.Content = []byte(body)
		}
		children = append(children, rawNode)
	}
	return waBinary.Node{
		Tag:     "message",
		Attrs:   attrs,
		Content: children,
	}
}

type spamListOptions struct {
	Target    types.JID
	Flow      string
	KnownChat *bool
	Source    types.JID
	Subject   string
	Messages  []store.Message
	ServerID  int64
	StatusTS  int64
}

func buildSpamListNode(opts spamListOptions) (waBinary.Node, error) {
	if opts.Target.IsEmpty() {
		return waBinary.Node{}, fmt.Errorf("target JID is required")
	}
	flow := strings.TrimSpace(opts.Flow)
	if flow == "" {
		return waBinary.Node{}, fmt.Errorf("--flow is required")
	}
	attrs := waBinary.Attrs{
		"jid":       opts.Target.ToNonAD().String(),
		"spam_flow": flow,
	}
	if opts.KnownChat != nil {
		if *opts.KnownChat {
			attrs["is_known_chat"] = "true"
		} else {
			attrs["is_known_chat"] = "false"
		}
	}
	if !opts.Source.IsEmpty() {
		attrs["source"] = opts.Source.ToNonAD().String()
	}
	if s := strings.TrimSpace(opts.Subject); s != "" {
		attrs["subject"] = s
	}
	var children []waBinary.Node
	if opts.ServerID > 0 {
		stAttrs := waBinary.Attrs{"server_id": strconv.FormatInt(opts.ServerID, 10)}
		if opts.StatusTS > 0 {
			stAttrs["t"] = strconv.FormatInt(opts.StatusTS, 10)
		}
		children = append(children, waBinary.Node{Tag: "status", Attrs: stAttrs})
	}
	for _, m := range opts.Messages {
		children = append(children, buildSpamMessageNode(m, opts.Target))
	}
	return waBinary.Node{
		Tag:     "spam_list",
		Attrs:   attrs,
		Content: children,
	}, nil
}

func collectReportEvidence(db *store.DB, chat types.JID, msgIDs []string, limit int) ([]store.Message, error) {
	if db == nil {
		return nil, nil
	}
	var out []store.Message
	if len(msgIDs) > 0 {
		for _, id := range msgIDs {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			m, err := db.GetMessage(chat.ToNonAD().String(), id)
			if err != nil {
				return nil, fmt.Errorf("message %s in %s: %w", id, chat.String(), err)
			}
			out = append(out, m)
		}
		return out, nil
	}
	if limit <= 0 {
		return nil, nil
	}
	page, err := db.ListMessages(store.ListMessagesParams{
		ChatJID: chat.ToNonAD().String(),
		Limit:   limit * 3,
	})
	if err != nil {
		return nil, nil
	}
	for _, m := range page {
		if m.FromMe {
			continue
		}
		out = append(out, m)
		if len(out) >= limit {
			break
		}
	}
	if len(out) == 0 {
		for _, m := range page {
			out = append(out, m)
			if len(out) >= limit {
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Timestamp.Before(out[j].Timestamp)
	})
	return out, nil
}

func resolveKnownChatFlag(db *store.DB, target types.JID, knownStr string) (*bool, error) {
	switch strings.ToLower(strings.TrimSpace(knownStr)) {
	case "", "auto":
		if db == nil {
			v := false
			return &v, nil
		}
		if c, err := db.GetContact(target.ToNonAD().String()); err == nil && (strings.TrimSpace(c.Name) != "" || strings.TrimSpace(c.Alias) != "") {
			v := true
			return &v, nil
		}
		if ch, err := db.GetChat(target.ToNonAD().String()); err == nil && strings.TrimSpace(ch.Name) != "" && ch.Name != ch.JID {
			v := true
			return &v, nil
		}
		v := false
		return &v, nil
	case "true", "yes", "1":
		v := true
		return &v, nil
	case "false", "no", "0":
		v := false
		return &v, nil
	default:
		return nil, fmt.Errorf("--known must be auto, true, or false")
	}
}

func runSpamReport(flags *rootFlags, opts spamListOptions, knownStr string, msgIDs []string, limit int, forceFlow, blockAfter, leaveAfter, dryRun bool) error {
	if !forceFlow && !isValidSpamFlow(opts.Flow) {
		return fmt.Errorf("unknown --flow %q (run `wacli report flows` or pass --force-flow)", opts.Flow)
	}
	if !dryRun {
		if err := flags.requireWritable(); err != nil {
			return err
		}
	}
	ctx, cancel := withTimeout(context.Background(), flags)
	defer cancel()
	a, lk, err := newApp(ctx, flags, !dryRun, false)
	if err != nil {
		return err
	}
	defer closeApp(a, lk)

	if opts.KnownChat == nil {
		k, err := resolveKnownChatFlag(a.DB(), opts.Target, knownStr)
		if err != nil {
			return err
		}
		opts.KnownChat = k
	}
	if len(opts.Messages) == 0 {
		evid, err := collectReportEvidence(a.DB(), opts.Target, msgIDs, limit)
		if err != nil {
			return err
		}
		opts.Messages = evid
	}
	if opts.Subject == "" && (opts.Target.Server == types.GroupServer || opts.Target.Server == types.NewsletterServer) {
		if ch, err := a.DB().GetChat(opts.Target.ToNonAD().String()); err == nil && strings.TrimSpace(ch.Name) != "" {
			opts.Subject = ch.Name
		}
	}

	node, err := buildSpamListNode(opts)
	if err != nil {
		return err
	}
	if dryRun {
		return emit(flags, map[string]any{
			"dry_run": true,
			"xmlns":   "spam",
			"type":    "set",
			"to":      types.ServerJID.String(),
			"node":    nodeToMap(node),
		})
	}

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
	resp, err := sendRawIQ(ctx, cli, "spam", "set", types.ServerJID, []waBinary.Node{node})
	if err != nil {
		return fmt.Errorf("spam report: %w", err)
	}
	res := map[string]any{
		"reported":       true,
		"target":         opts.Target.ToNonAD().String(),
		"spam_flow":      opts.Flow,
		"messages_count": len(opts.Messages),
		"response":       resp,
	}
	if blockAfter && opts.Target.Server == types.DefaultUserServer {
		if _, err := a.WA().UpdateBlocklist(ctx, opts.Target, true); err != nil {
			res["block_error"] = err.Error()
			fmt.Fprintf(os.Stderr, "warning: reported, but block failed: %v\n", err)
		} else {
			res["blocked"] = true
		}
	}
	if leaveAfter && opts.Target.Server == types.GroupServer {
		if err := a.WA().LeaveGroup(ctx, opts.Target); err != nil {
			res["leave_error"] = err.Error()
			fmt.Fprintf(os.Stderr, "warning: reported, but leave failed: %v\n", err)
		} else {
			res["left"] = true
		}
	}
	return emit(flags, res)
}

func newReportCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Report spam users, groups, channels or messages (xmlns=spam, experimental)",
	}

	var uFlow, uKnown string
	var uMsgIDs []string
	var uLimit int
	var uBlock, uForceFlow, uDryRun bool
	userCmd := &cobra.Command{
		Use:   "user <phone|jid>",
		Short: "Report a user without opening the chat (--block also blocks while keeping history)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runSpamReport(flags, spamListOptions{Target: j, Flow: uFlow}, uKnown, uMsgIDs, uLimit, uForceFlow, uBlock, false, uDryRun)
		},
	}
	userCmd.Flags().StringVar(&uFlow, "flow", "overflow_menu_report", "spam_flow origin (see `wacli report flows`)")
	userCmd.Flags().StringVar(&uKnown, "known", "auto", "is_known_chat attribute: auto|true|false")
	userCmd.Flags().StringArrayVar(&uMsgIDs, "message-id", nil, "specific message ID from local store to include (repeatable)")
	userCmd.Flags().IntVar(&uLimit, "limit", 5, "number of recent local messages to attach as evidence")
	userCmd.Flags().BoolVar(&uBlock, "block", false, "also block the user after reporting (keeps local chat)")
	userCmd.Flags().BoolVar(&uForceFlow, "force-flow", false, "allow custom --flow values outside APK list")
	userCmd.Flags().BoolVar(&uDryRun, "dry-run", false, "print the IQ stanza without sending")
	cmd.AddCommand(userCmd)

	var gFlow, gKnown, gSource, gSubject string
	var gMsgIDs []string
	var gLimit int
	var gLeave, gForceFlow, gDryRun bool
	groupCmd := &cobra.Command{
		Use:   "group <group-jid>",
		Short: "Report a group (--leave also exits the group)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := parseGroupJID(args[0])
			if err != nil {
				return err
			}
			var src types.JID
			if strings.TrimSpace(gSource) != "" {
				src, err = wa.ParseUserOrJID(gSource)
				if err != nil {
					return fmt.Errorf("parse --source: %w", err)
				}
			}
			return runSpamReport(flags, spamListOptions{Target: j, Flow: gFlow, Source: src, Subject: gSubject}, gKnown, gMsgIDs, gLimit, gForceFlow, false, gLeave, gDryRun)
		},
	}
	groupCmd.Flags().StringVar(&gFlow, "flow", "group_spam_banner_report", "spam_flow origin")
	groupCmd.Flags().StringVar(&gKnown, "known", "auto", "is_known_chat: auto|true|false")
	groupCmd.Flags().StringVar(&gSource, "source", "", "inviter/adder user JID if known")
	groupCmd.Flags().StringVar(&gSubject, "subject", "", "group subject override (default: stored chat name)")
	groupCmd.Flags().StringArrayVar(&gMsgIDs, "message-id", nil, "specific message ID from local store (repeatable)")
	groupCmd.Flags().IntVar(&gLimit, "limit", 5, "number of recent local messages to attach")
	groupCmd.Flags().BoolVar(&gLeave, "leave", false, "leave the group after reporting")
	groupCmd.Flags().BoolVar(&gForceFlow, "force-flow", false, "allow custom --flow")
	groupCmd.Flags().BoolVar(&gDryRun, "dry-run", false, "print the IQ stanza without sending")
	cmd.AddCommand(groupCmd)

	var cFlow, cKnown, cSubject string
	var cMsgIDs []string
	var cLimit int
	var cServerID, cStatusTS int64
	var cForceFlow, cDryRun bool
	chanCmd := &cobra.Command{
		Use:   "channel <channel-jid>",
		Short: "Report a WhatsApp channel (newsletter)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := parseChannelJID(args[0])
			if err != nil {
				return err
			}
			return runSpamReport(flags, spamListOptions{Target: j, Flow: cFlow, Subject: cSubject, ServerID: cServerID, StatusTS: cStatusTS}, cKnown, cMsgIDs, cLimit, cForceFlow, false, false, cDryRun)
		},
	}
	chanCmd.Flags().StringVar(&cFlow, "flow", "newsletter_info_report", "spam_flow origin")
	chanCmd.Flags().StringVar(&cKnown, "known", "auto", "is_known_chat: auto|true|false")
	chanCmd.Flags().StringVar(&cSubject, "subject", "", "channel name/subject override")
	chanCmd.Flags().Int64Var(&cServerID, "server-id", 0, "optional channel status/post server_id")
	chanCmd.Flags().Int64Var(&cStatusTS, "status-ts", 0, "optional unix timestamp for --server-id")
	chanCmd.Flags().StringArrayVar(&cMsgIDs, "message-id", nil, "specific stored message ID (repeatable)")
	chanCmd.Flags().IntVar(&cLimit, "limit", 5, "number of recent local messages to attach")
	chanCmd.Flags().BoolVar(&cForceFlow, "force-flow", false, "allow custom --flow")
	chanCmd.Flags().BoolVar(&cDryRun, "dry-run", false, "print the IQ stanza without sending")
	cmd.AddCommand(chanCmd)

	var mFlow, mKnown string
	var mBlock, mForceFlow, mDryRun bool
	msgCmd := &cobra.Command{
		Use:   "message <chat> <msg-id>...",
		Short: "Report specific stored message(s) in a chat",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			j, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runSpamReport(flags, spamListOptions{Target: j, Flow: mFlow}, mKnown, args[1:], 0, mForceFlow, mBlock, false, mDryRun)
		},
	}
	msgCmd.Flags().StringVar(&mFlow, "flow", "message_menu", "spam_flow origin")
	msgCmd.Flags().StringVar(&mKnown, "known", "auto", "is_known_chat: auto|true|false")
	msgCmd.Flags().BoolVar(&mBlock, "block", false, "also block user after reporting")
	msgCmd.Flags().BoolVar(&mForceFlow, "force-flow", false, "allow custom --flow")
	msgCmd.Flags().BoolVar(&mDryRun, "dry-run", false, "print the IQ stanza without sending")
	cmd.AddCommand(msgCmd)

	cmd.AddCommand(&cobra.Command{
		Use:   "flows",
		Short: "List valid spam_flow entry points extracted from WhatsApp APK",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return emit(flags, knownSpamFlows)
		},
	})
	return cmd
}
