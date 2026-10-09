package main

import (
	"context"
	"fmt"
	"os"

	"github.com/openclaw/wacli/internal/out"
	"github.com/openclaw/wacli/internal/wa"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow/types"
)

func newBlockCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "block <phone|jid>",
		Short: "Block a contact",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBlockUpdate(flags, args[0], true)
		},
	}
	return cmd
}

func newUnblockCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "unblock <phone|jid>",
		Short: "Unblock a contact",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBlockUpdate(flags, args[0], false)
		},
	}
}

func newBlocklistCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "blocklist",
		Short: "List blocked contacts (live)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withTimeout(context.Background(), flags)
			defer cancel()
			a, lk, err := newApp(ctx, flags, true, false)
			if err != nil {
				return err
			}
			defer closeApp(a, lk)
			if err := a.EnsureAuthed(ctx); err != nil {
				return err
			}
			if err := a.Connect(ctx, false, nil); err != nil {
				return err
			}
			jids, err := a.WA().GetBlocklist(ctx)
			if err != nil {
				return err
			}
			return writeBlocklist(flags, jids)
		},
	}
}

func runBlockUpdate(flags *rootFlags, target string, block bool) error {
	if err := flags.requireWritable(); err != nil {
		return err
	}
	jid, err := wa.ParseUserOrJID(target)
	if err != nil {
		return err
	}
	ctx, cancel := withTimeout(context.Background(), flags)
	defer cancel()
	a, lk, err := newApp(ctx, flags, true, false)
	if err != nil {
		return err
	}
	defer closeApp(a, lk)
	if err := a.EnsureAuthed(ctx); err != nil {
		return err
	}
	if err := a.Connect(ctx, false, nil); err != nil {
		return err
	}
	jids, err := a.WA().UpdateBlocklist(ctx, jid, block)
	if err != nil {
		return err
	}
	if !flags.asJSON {
		verb := "Blocked"
		if !block {
			verb = "Unblocked"
		}
		fmt.Fprintf(os.Stdout, "%s %s\n", verb, jid.ToNonAD())
	}
	return writeBlocklist(flags, jids)
}

func writeBlocklist(flags *rootFlags, jids []types.JID) error {
	list := make([]string, 0, len(jids))
	for _, j := range jids {
		list = append(list, j.String())
	}
	if flags.asJSON {
		return out.WriteJSON(os.Stdout, list)
	}
	fmt.Fprintf(os.Stdout, "%d blocked\n", len(list))
	for _, j := range list {
		fmt.Fprintln(os.Stdout, j)
	}
	return nil
}
