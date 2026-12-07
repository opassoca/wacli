package wa

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// GetBlocklist returns the account's blocked JIDs from the live session.
func (c *Client) GetBlocklist(ctx context.Context) ([]types.JID, error) {
	c.mu.Lock()
	cli := c.client
	c.mu.Unlock()
	if cli == nil || !cli.IsConnected() {
		return nil, fmt.Errorf("not connected")
	}
	bl, err := cli.GetBlocklist(ctx, "")
	if err != nil {
		return nil, err
	}
	if bl == nil {
		return nil, nil
	}
	return bl.LIDs(), nil
}

// UpdateBlocklist blocks or unblocks a user and returns the resulting list.
func (c *Client) UpdateBlocklist(ctx context.Context, jid types.JID, block bool) ([]types.JID, error) {
	c.mu.Lock()
	cli := c.client
	c.mu.Unlock()
	if cli == nil || !cli.IsConnected() {
		return nil, fmt.Errorf("not connected")
	}
	action := events.BlocklistChangeActionUnblock
	if block {
		action = events.BlocklistChangeActionBlock
	}
	bl, err := cli.UpdateBlocklist(ctx, jid.ToNonAD(), action, "")
	if err != nil {
		return nil, err
	}
	if bl == nil {
		return nil, nil
	}
	return bl.LIDs(), nil
}
