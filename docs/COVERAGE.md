# Coverage map (fork)

Commands added in this fork on top of upstream, by whatsmeow capability.

| Area | Commands |
| --- | --- |
| Privacy | `privacy get/set/status/disappearing`, `disappear <chat> <timer>` |
| Groups | `groups photo/approval-mode/add-mode/link/unlink/subgroups/community-members/invite-info` |
| Channels | `channels create/mute/unmute/messages/updates/live/react/viewed` |
| Contacts | `contacts qr/qr-resolve/devices/bizlink` |
| Calls / presence | `calls reject`, `presence subscribe` |
| Misc | `bots list`, `stickers pack`, `orders get` |
| Business | `biz catalog/collections` (`w:biz:catalog`), `biz feedback` (`w:biz:msg_feedback`) |
| Safety | `report user/group/channel/message/flows` (`xmlns=spam`, `spam_list` from APK RE) |
| Messages | `send contact/event/pin` (direct send: stop `sync --follow` first), `messages star/unstar` |
| Labels | `labels create/delete/chat/message` (app state; needs synced app-state keys) |
| Network | global `--proxy` (socks5/http) or `WACLI_PROXY` |
| Automation | `block/unblock/blocklist`, `monitor`, `autoreply`, `media sync`, `dashboard`, `ai draft`, `serve` |
| Protocol | `raw iq` (any IQ stanza), `raw namespaces` (xmlns found in the APK), `raw push-config` |

## Reverse engineering

`raw namespaces` lists the 30 IQ namespaces extracted from the WhatsApp APK strings.
Namespaces marked "raw only" have no dedicated command: probe them with `raw iq`
(`get` is read-only; `set` is blocked by `--read-only`). Shapes are not guaranteed:
verify with a throwaway account before relying on them.

## Not covered

- Spam reports (`wacli report`) use `DangerousInternals().SendIQ` with `xmlns="spam"` (`spam_list`) extracted from WhatsApp Android 2.26.49.1; verify against a test target before bulk use.
- Payments (`w:pay`), account defence, interop: raw only.
