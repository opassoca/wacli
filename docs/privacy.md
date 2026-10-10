# privacy

Read when: changing privacy settings or disappearing-message timers.

All commands are live: they connect to WhatsApp. Writes are blocked by `--read-only`.

## Commands

```bash
wacli privacy get
wacli privacy set <name> <value>
wacli privacy status
wacli privacy disappearing <off|24h|7d|90d>
wacli disappear <chat> <off|24h|7d|90d>
```

## Notes

- Names for `set`: `groupadd last status profile readreceipts online calladd messages defense stickers`.
- Values: `all contacts contact_blacklist contact_allowlist none match_last_seen known on_standard off`. Each name accepts only a subset; WhatsApp rejects invalid pairs.
- `privacy status` shows who can see your status updates.
- `privacy disappearing` sets the default timer for new chats; `disappear` sets one chat or group.

## Examples

```bash
wacli privacy set last contacts
wacli privacy set readreceipts none
wacli disappear 123456789@g.us 7d
```
