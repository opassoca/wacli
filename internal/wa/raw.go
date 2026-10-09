package wa

import (
	"fmt"

	"go.mau.fi/whatsmeow"
)

// Raw returns the live whatsmeow client. It fails when the session is not connected.
func (c *Client) Raw() (*whatsmeow.Client, error) {
	c.mu.Lock()
	cli := c.client
	c.mu.Unlock()
	if cli == nil || !cli.IsConnected() {
		return nil, fmt.Errorf("not connected")
	}
	return cli, nil
}
