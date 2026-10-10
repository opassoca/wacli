# business, labels, stickers, bots

Read when: working with WhatsApp Business catalogs, orders, labels, sticker packs or Meta AI bots.

## Commands

```bash
wacli biz catalog <business> [--limit 20]
wacli biz collections <business>
wacli orders get <order-id> <token>
wacli labels create <label-id> <name> [--color N]
wacli labels delete <label-id>
wacli labels chat <chat> <label-id> [--remove]
wacli labels message <chat> <msg-id> <label-id> [--remove]
wacli stickers pack <pack-id>
wacli bots list
wacli profile business --jid <jid>
```

## Notes

- `biz catalog|collections` use the `w:biz:catalog` namespace; request shapes follow Baileys and are not verified live. Output is the raw node as JSON.
- `labels` use app state and need app-state keys already synced (run `wacli sync` first).
- Everything except `labels` and `profile business` is a live read.
