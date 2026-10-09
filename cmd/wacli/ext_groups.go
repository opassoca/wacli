package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// addGroupsExt adds the group/community features whatsmeow supports and wacli lacked.
func addGroupsExt(cmd *cobra.Command, flags *rootFlags) {
	cmd.AddCommand(&cobra.Command{
		Use:   "photo <group> <image.jpg>",
		Short: "Set the group picture (JPEG)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			g, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			st, err := os.Stat(args[1])
			if err != nil {
				return err
			}
			if st.Size() > 8<<20 {
				return fmt.Errorf("image too large (%d bytes, max 8 MiB)", st.Size())
			}
			img, err := os.ReadFile(args[1])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				id, err := cli.SetGroupPhoto(ctx, g, img)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"group": g.String(), "picture_id": id})
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "approval-mode <group> <on|off>",
		Short: "Require admin approval for new members",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			g, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			on, err := parseOnOff(args[1])
			if err != nil {
				return err
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SetGroupJoinApprovalMode(ctx, g, on); err != nil {
					return err
				}
				return emit(flags, map[string]any{"group": g.String(), "approval": on})
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "add-mode <group> <admin|all>",
		Short: "Who can add members: only admins or all members",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			g, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			var mode types.GroupMemberAddMode
			switch strings.ToLower(args[1]) {
			case "admin":
				mode = types.GroupMemberAddModeAdmin
			case "all":
				mode = types.GroupMemberAddModeAllMember
			default:
				return fmt.Errorf("expected admin|all, got %q", args[1])
			}
			return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
				if err := cli.SetGroupMemberAddMode(ctx, g, mode); err != nil {
					return err
				}
				return emit(flags, map[string]any{"group": g.String(), "add_mode": string(mode)})
			})
		},
	})
	for _, link := range []bool{true, false} {
		link := link
		use, short := "unlink <community> <group>", "Remove a group from a community"
		if link {
			use, short = "link <community> <group>", "Add a group to a community"
		}
		cmd.AddCommand(&cobra.Command{
			Use:   use,
			Short: short,
			Args:  cobra.ExactArgs(2),
			RunE: func(cmd *cobra.Command, args []string) error {
				parent, err := wa.ParseUserOrJID(args[0])
				if err != nil {
					return err
				}
				child, err := wa.ParseUserOrJID(args[1])
				if err != nil {
					return err
				}
				return runLive(flags, true, func(ctx context.Context, cli *whatsmeow.Client) error {
					if link {
						err = cli.LinkGroup(ctx, parent, child)
					} else {
						err = cli.UnlinkGroup(ctx, parent, child)
					}
					if err != nil {
						return err
					}
					return emit(flags, map[string]any{"community": parent.String(), "group": child.String(), "linked": link})
				})
			},
		})
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "subgroups <community>",
		Short: "List the groups inside a community (live)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := wa.ParseUserOrJID(args[0])
			if err != nil {
				return err
			}
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				subs, err := cli.GetSubGroups(ctx, c)
				if err != nil {
					return err
				}
				res := make([]map[string]any, 0, len(subs))
				for _, s := range subs {
					res = append(res, map[string]any{"jid": s.JID.String(), "name": s.Name, "default": s.IsDefaultSubGroup})
				}
				return emit(flags, res)
			})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "invite-info <code|link>",
		Short: "Preview a group from an invite link without joining",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			code := strings.TrimPrefix(strings.TrimSpace(args[0]), "https://chat.whatsapp.com/")
			return runLive(flags, false, func(ctx context.Context, cli *whatsmeow.Client) error {
				info, err := cli.GetGroupInfoFromLink(ctx, code)
				if err != nil {
					return err
				}
				return emit(flags, map[string]any{"jid": info.JID.String(), "name": info.Name, "topic": info.Topic, "participants": len(info.Participants), "announce": info.IsAnnounce, "locked": info.IsLocked, "community": info.IsParent})
			})
		},
	})
}
