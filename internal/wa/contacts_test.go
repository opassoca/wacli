package wa

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestResolveChatNameUsesLocalContactForBroadcastList(t *testing.T) {
	c, err := New(Options{StorePath: newPairedSessionStore(t), KeyStateStore: newTestKeyStateStore(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	list := types.NewJID("1700000000", types.BroadcastServer)
	if err := c.client.Store.Contacts.PutContactName(t.Context(), list, "", "Choir"); err != nil {
		t.Fatal(err)
	}
	if got := c.ResolveChatName(t.Context(), list, "Sender"); got != "Choir" {
		t.Fatalf("ResolveChatName = %q, want Choir", got)
	}
	unknown := types.NewJID("1700000001", types.BroadcastServer)
	if got := c.ResolveChatName(t.Context(), unknown, " Sender "); got != "Sender" {
		t.Fatalf("ResolveChatName without contact = %q, want Sender", got)
	}
	if got := c.ResolveChatName(t.Context(), unknown, "-"); got != unknown.String() {
		t.Fatalf("ResolveChatName without name = %q, want %q", got, unknown)
	}
}

func TestResolveLIDToPNResolvesOwnLID(t *testing.T) {
	c, err := New(Options{StorePath: newPairedSessionStore(t), KeyStateStore: newTestKeyStateStore(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ownPN := types.NewJID("5521992860172", types.DefaultUserServer)
	ownLID := types.NewJID("85118366576740", types.HiddenUserServer)
	c.client.Store.ID = &types.JID{User: ownPN.User, Device: 19, Server: types.DefaultUserServer}
	c.client.Store.LID = types.JID{User: ownLID.User, Device: 19, Server: types.HiddenUserServer}

	if got := c.ResolveLIDToPN(t.Context(), ownLID); got != ownPN {
		t.Fatalf("ResolveLIDToPN(ownLID) = %q, want %q", got, ownPN)
	}
	withDevice := types.JID{User: ownLID.User, Device: 7, Server: types.HiddenUserServer}
	wantWithDevice := types.JID{User: ownPN.User, Device: 7, Server: types.DefaultUserServer}
	if got := c.ResolveLIDToPN(t.Context(), withDevice); got != wantWithDevice {
		t.Fatalf("ResolveLIDToPN(ownLID:7) = %q, want %q", got, wantWithDevice)
	}

	otherLID := types.NewJID("12345678901234", types.HiddenUserServer)
	otherPN := types.NewJID("5511988887777", types.DefaultUserServer)
	if err := c.client.Store.LIDs.PutLIDMapping(t.Context(), otherLID, otherPN); err != nil {
		t.Fatal(err)
	}
	if got := c.ResolveLIDToPN(t.Context(), otherLID); got != otherPN {
		t.Fatalf("ResolveLIDToPN(otherLID) = %q, want %q", got, otherPN)
	}
}
