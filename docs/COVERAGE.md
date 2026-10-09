# Coverage map (fork)

Commands added in this fork on top of upstream, by whatsmeow capability.

| Area | Commands |
| --- | --- |
| Privacy | `privacy get/set/status/disappearing`, `disappear <chat> <timer>` |
| Groups | `groups photo/approval-mode/add-mode/link/unlink/subgroups/invite-info` |
| Channels | `channels create/mute/unmute/messages/react/viewed` |
| Contacts | `contacts qr/qr-resolve/devices/bizlink` |
| Calls / presence | `calls reject`, `presence subscribe` |
| Misc | `bots list`, `stickers pack`, `orders get` |
| Business | `biz catalog/collections` (w:biz:catalog; request shape from Baileys, untested live) |
| Automation | `block/unblock/blocklist`, `monitor`, `autoreply`, `media sync`, `dashboard`, `ai draft`, `serve` |
| Protocol | `raw iq` (any IQ stanza), `raw namespaces` (xmlns found in the APK) |

## Reverse engineering

`raw namespaces` lists the 30 IQ namespaces extracted from the WhatsApp APK strings.
Namespaces marked "raw only" have no dedicated command: probe them with `raw iq`
(`get` is read-only; `set` is blocked by `--read-only`). Shapes are not guaranteed:
verify with a throwaway account before relying on them.

## Not covered

- Spam reports (not exposed by the whatsmeow public API).
- Payments (`w:pay`), account defence, interop: raw only.
