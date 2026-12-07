package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

// jsonToNode converts {"tag":..,"attrs":{..},"content":string|node|[node]} to a binary node.
func jsonToNode(v any) (waBinary.Node, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return waBinary.Node{}, fmt.Errorf("node must be an object with \"tag\"")
	}
	tag, _ := m["tag"].(string)
	if tag == "" {
		return waBinary.Node{}, fmt.Errorf("node without \"tag\"")
	}
	n := waBinary.Node{Tag: tag, Attrs: waBinary.Attrs{}}
	if at, ok := m["attrs"].(map[string]any); ok {
		for k, val := range at {
			n.Attrs[k] = fmt.Sprint(val)
		}
	}
	switch c := m["content"].(type) {
	case nil:
	case string:
		n.Content = c
	case map[string]any:
		child, err := jsonToNode(c)
		if err != nil {
			return n, err
		}
		n.Content = []waBinary.Node{child}
	case []any:
		kids := make([]waBinary.Node, 0, len(c))
		for _, k := range c {
			child, err := jsonToNode(k)
			if err != nil {
				return n, err
			}
			kids = append(kids, child)
		}
		n.Content = kids
	default:
		return n, fmt.Errorf("unsupported content type %T", c)
	}
	return n, nil
}

func nodeToMap(n waBinary.Node) map[string]any {
	res := map[string]any{"tag": n.Tag}
	if len(n.Attrs) > 0 {
		at := map[string]string{}
		for k, v := range n.Attrs {
			at[k] = fmt.Sprint(v)
		}
		res["attrs"] = at
	}
	switch c := n.Content.(type) {
	case []waBinary.Node:
		kids := make([]map[string]any, 0, len(c))
		for _, k := range c {
			kids = append(kids, nodeToMap(k))
		}
		res["content"] = kids
	case []byte:
		if utf8.Valid(c) && !strings.ContainsAny(string(c), "\x00\x01\x02\x03\x04\x05\x06\x07\x08") {
			res["content"] = string(c)
		} else {
			res["content_b64"] = base64.StdEncoding.EncodeToString(c)
		}
	case string:
		res["content"] = c
	}
	return res
}

func sendRawIQ(ctx context.Context, cli *whatsmeow.Client, ns, typ string, to types.JID, content []waBinary.Node) (map[string]any, error) {
	resp, err := cli.DangerousInternals().SendIQ(ctx, whatsmeow.DangerousInfoQuery{
		Namespace: ns,
		Type:      whatsmeow.DangerousInfoQueryType(typ),
		To:        to,
		Content:   content,
	})
	if err != nil {
		return nil, err
	}
	return nodeToMap(*resp), nil
}

// waNamespaces are the IQ namespaces found in the WhatsApp Android APK (static strings).
var waNamespaces = []struct{ NS, Note string }{
	{"encrypt", "prekeys/identity; handled by whatsmeow"},
	{"fb:thrift_iq", "Meta thrift bridge; raw only"},
	{"privacy", "wacli privacy"},
	{"spam", "spam reports; wacli report"},
	{"status", "wacli send status / privacy status"},
	{"urn:xmpp:ping", "keepalive; whatsmeow"},
	{"urn:xmpp:whatsapp:account", "account notifications; whatsmeow"},
	{"urn:xmpp:whatsapp:dirty", "dirty bits; whatsmeow"},
	{"urn:xmpp:whatsapp:push", "push config; raw only"},
	{"usync", "contact/device sync; wacli contacts check/devices"},
	{"w:account_defence", "raw only"},
	{"w:auth:backup:token", "raw only"},
	{"w:auth:key", "raw only"},
	{"w:biz", "wacli profile business"},
	{"w:biz:catalog", "wacli biz catalog|collections"},
	{"w:biz:directory", "raw only"},
	{"w:biz:msg_feedback", "wacli biz feedback"},
	{"w:biz:p2b_report", "raw only"},
	{"w:comms", "raw only"},
	{"w:comms:chat", "raw only"},
	{"w:g2", "groups; wacli groups"},
	{"w:gp2", "groups/communities; wacli groups"},
	{"w:interop", "raw only"},
	{"w:mex", "GraphQL (channels); wacli channels"},
	{"w:n6b", "raw only"},
	{"w:p0b", "raw only"},
	{"w:pay", "payments; raw only"},
	{"w:profile:picture", "wacli profile"},
	{"w:qr", "multi-device pairing; wacli auth"},
	{"w:stats", "raw only"},
	{"w:sync:app:state", "app state; wacli sync"},
}

func newRawCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "raw",
		Short: "Low-level protocol access (experimental)",
	}
	var ns, typ, to, content string
	iq := &cobra.Command{
		Use:   "iq",
		Short: "Send an arbitrary IQ stanza and print the response node as JSON",
		Long: "Content is JSON: a node {\"tag\":\"x\",\"attrs\":{\"k\":\"v\"},\"content\":\"text\"|node|[nodes]} or an array of nodes.\n" +
			"Example: wacli raw iq --xmlns w:biz:catalog --type get --content '{\"tag\":\"product_catalog\",\"attrs\":{\"jid\":\"<biz>\"}}'\n" +
			"`set` queries modify state and are blocked in --read-only mode.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if ns == "" {
				return fmt.Errorf("--xmlns is required")
			}
			typ = strings.ToLower(typ)
			if typ != "get" && typ != "set" {
				return fmt.Errorf("--type must be get or set")
			}
			var nodes []waBinary.Node
			if strings.TrimSpace(content) != "" {
				var v any
				if err := json.Unmarshal([]byte(content), &v); err != nil {
					return fmt.Errorf("--content: %w", err)
				}
				list, ok := v.([]any)
				if !ok {
					list = []any{v}
				}
				for _, item := range list {
					n, err := jsonToNode(item)
					if err != nil {
						return err
					}
					nodes = append(nodes, n)
				}
			}
			target := types.ServerJID
			if to != "" {
				j, err := wa.ParseUserOrJID(to)
				if err != nil {
					return err
				}
				target = j
			}
			return runLive(flags, typ == "set", func(ctx context.Context, cli *whatsmeow.Client) error {
				res, err := sendRawIQ(ctx, cli, ns, typ, target, nodes)
				if err != nil {
					return err
				}
				return emit(flags, res)
			})
		},
	}
	iq.Flags().StringVar(&ns, "xmlns", "", "IQ namespace, e.g. w:biz:catalog")
	iq.Flags().StringVar(&typ, "type", "get", "get or set")
	iq.Flags().StringVar(&to, "to", "", "target JID (default s.whatsapp.net)")
	iq.Flags().StringVar(&content, "content", "", "JSON node or array of nodes")
	cmd.AddCommand(iq)
	cmd.AddCommand(&cobra.Command{
		Use:   "push-config",
		Short: "Show the server push-notification config node (urn:xmpp:whatsapp:push)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				n, err := cli.GetServerPushNotificationConfig(ctx)
				if err != nil {
					return err
				}
				return emit(flags, nodeToMap(*n))
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "namespaces",
		Short: "List IQ namespaces found in the WhatsApp APK and how wacli covers them",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			res := make([]map[string]string, 0, len(waNamespaces))
			for _, n := range waNamespaces {
				res = append(res, map[string]string{"xmlns": n.NS, "coverage": n.Note})
			}
			return emit(flags, res)
		},
	})
	return cmd
}
