# Changelog

## Unreleased

### Fork additions

- Fork: README now flags the fork as experimental and lists known issues found in live testing.
- Fork: add `privacy`, `disappear`, group photo/approval/add-mode/communities, channel create/mute/messages/updates/live/react/viewed, contact QR/devices/bizlink, `calls reject`, `presence subscribe`, `send contact|event|pin`, `messages star|unstar`, `labels`, `bots`, `stickers`, `orders`, `biz`, global `--proxy`.
- Fork: add `raw iq`, `raw namespaces` (xmlns found in the WhatsApp APK) and `raw push-config` for protocol probing.
- Fork: add `block|unblock|blocklist`, `send text --live-check`, `monitor`, `autoreply`, `media sync`, `dashboard`, `ai draft`, `serve` and `auth import-baileys`.
- Fork fixes: monitor/autoreply no longer miss same-second messages or reply to status/channels; media sync cannot escape `--to` and no longer overwrites same-named files; dashboard strips terminal escapes; `import-baileys --force` removes the old device; group cache errors are reported.
- Fork: add `report` (`user`, `group`, `channel`, `message`, `flows`) via `xmlns="spam"` (`spam_list`), `biz feedback` (`w:biz:msg_feedback`), and fix own-LID resolution in `ResolveLIDToPN`.

### Upstream

- Messages: preserve explicit mentions in edits with `messages edit --mention`, including delegation to a running sync; older sync processes reject mention edits with an upgrade hint. Thanks @brandon-julio-t (#603, #604).
- Accounts: support `WACLI_CONFIG` to relocate the account config independently of store overrides, preserving relative store paths. Thanks @repoles (#426).
- Messages: extract searchable text from rich responses in live and history sync, including Meta AI replies. Thanks @ImLukeF and @greenido (#582, #591).
- Groups: delegate creation and invite-link get/reset through a running sync, preserving caller deadlines and rejecting non-group targets. Thanks @carlosrve and @rautility (#583, #551).
- Profile: delegate picture lookups through a running sync outside the send queue, preserving the original command timeout. Thanks @nicolasbiondic and @agents-nils (#527, #596).
- History: add `backfill --before MSG_ID` to recover gaps preceding a stored message. Thanks @ThomasMarcelin754 (#477).
- Send: add native contact cards from validated vCard input or name/phone fields, including delegation through a running sync. Thanks @BrOrlandi (#579, #578).
- Messages: show quoted authors and media captions while preserving complete quotes in full output and literal audio captions. Thanks @aleixrodriala (#576).
- Send: accept caller-provided voice-note duration and waveform, report missing probes, and reject metadata sends on older sync processes. Thanks @larskluge (#562).
- Groups: add pictures, join-approval and member-add controls, and community group listing/linking. Thanks @muriloprataviera (#479).
- Media: stream direct downloads with bounded memory and allow an explicit download cap up to 2 GiB, including delegated and phone-retry downloads. Thanks @GabrielRiosZ7 (#597).

## 0.27.0 - 2026-12-05

**Highlights:** send status broadcasts through a running sync, preserve incoming edits and message order, and keep chat names and link previews intact.

- Send: delegate text and media status broadcasts to a running sync process, preserving styling and captions while keeping the original command timeout (#584).
- Sync: apply a contact's edits to messages in a 1:1 chat instead of dropping them with `encrypted_edit_chat_mismatch`. Thanks @brandon-julio-t (#602, #601).
- Sync: keep outgoing messages from naming chats after this account’s own push name, and preserve stored chat names when metadata is unavailable. Thanks @nicolasbiondic (#574).
- Messages: retain the original timestamp and conversation order when an identical received message is redelivered, while preserving content-freshness checks. Thanks @nicolasbiondic (#573).
- Chats: preserve pinned-first ordering when resolving hidden-user chats to phone-number identities. Thanks @JohanesPeterV (#605).
- Send: read link-preview metadata from the first 1 MiB of large pages instead of discarding the preview. Thanks @DarackNanto (#592).
- Sync: skip unattributed delivery receipts without permanently suppressing successful-sync freshness, and warn once per sync. Thanks @lnv-louis (#593).
- Dependencies: refresh eligible WhatsApp, networking and SQL tooling modules, pnpm, GoReleaser and pinned CI actions after the 48-hour cooldown; retain Go 1.27.0 and Node 24 minimums.
- Dependencies: refresh eligible WhatsApp and SQL tooling modules plus pnpm 12.26.0 after the 48-hour cooldown; skip recovery requests for unavailable view-once and sender-dropped messages, and retain Go 1.27.0 and Node 24 minimums and the patched Go 1.27.4 toolchain.
- Use the shared Crabbox skill for maintainer proof instead of a vendored workflow copy; document installation and preserve repository approval rules.

## 0.26.1 - 2026-11-15

**Highlights:** preserve call history and caller identities through chat reconciliation, and fix Go security vulnerabilities.

- Calls: preserve call history and caller identities when hidden-user chats are reconciled with phone-number chats. Thanks @rsampayo (#571).
- Security: build with Go 1.27.4 to fix GO-2026-6859 while retaining the Go 1.27.0 source minimum. Thanks @artemgetmann (#568).
- Dependencies: refresh eligible WhatsApp, SQLite, Go support and SQL tooling modules, pnpm, Node build tooling, GoReleaser, and the vulnerability scanner after the 48-hour cooldown; retain Go 1.27.0 and Node 24 minimums.

## 0.26.0 - 2026-11-05

**Highlights:** fresh own replies mark chats read, broadcast sync avoids long stalls, business attachments and M4A audio arrive intact, and networking security fixes.

- Chats: mark a chat read through a fresh reply from this account or `wacli send`, preserving later arrivals; history imports, duplicate replies, reactions, edits, calls, and poll votes leave unread state intact. Thanks @nicolasbiondic (#533).
- Sync: name broadcast-list chats from local contacts instead of a group query that WhatsApp never answers, so each broadcast message no longer blocks event handling for 75 seconds and stalls `sync --once`. Thanks @ViaxCo (#550).
- Send: send `.m4a` files as `audio/mp4` instead of the system MIME table's `audio/mp4a-latm`, which WhatsApp clients hide. Thanks @ViaxCo (#549).
- Messages: preserve document, image, and video header attachments from business templates, interactive messages, and button messages during live and history sync, keeping their body text and enabling normal media downloads. Thanks @daghreri (#543).
- Sync: keep valid delivery/read receipts after malformed entries in the same batch, report invalid input separately from storage failures, and keep incomplete syncs from advancing freshness. Thanks @jesusvillota (#537).
- Sync: name the protocol message type in unhandled-payload warnings (`protocolMessage:APP_STATE_SYNC_KEY_SHARE` instead of `protocolMessage`), so a `(message)` placeholder from an internal control can be told apart from a missed mutation. Thanks @3li7alaki (#547, #546).
- Dependencies: fix reachable HTML parsing vulnerabilities with x/net 0.62.0 and refresh eligible WhatsApp, SQL tooling, gRPC, YAML, and pnpm dependencies after the 48-hour cooldown, retaining Go 1.27.0 and Node 24 minimums.
- CI: schedule weekly CodeQL main scans while retaining PR and manual analysis.

## 0.25.1 - 2026-10-26

**Highlights:** reliable slow file and voice uploads, plus complete decoding of wrapped history and video notes.

- Send: extend the `send file` and `send voice` attempt timeout by one second per 64 KiB, so uploads slower than 45 seconds no longer fail with `send timed out after 45s`. Thanks @ViaxCo (#535, #534).

- Messages: read wrapped history payloads, grouped iPhone contact-card fields, and round video notes with their media and reply context. Thanks @emanuma03-alt (#529).

- Dependencies: update the GraphQL parser after the 48-hour cooldown, preserving Go 1.27.0 and Node 24 minimums.

## 0.25.0 - 2026-10-23

**Highlights:** opt-in file uploads up to 2048 MiB, durable poll vote retractions, and reliable uncached media downloads.

- Send: add `send file --max-size-mb` to raise the 100 MiB upload cap per send, up to 2048 MiB, with bounded validation and forwarding to a running `sync` delegate. Thanks @aleixrodriala (#525).
- Polls: retain timestamped vote retractions so older live/history replay, restarts, and phone/LID reconciliation cannot restore withdrawn selections. Thanks @shaun0927 (#516).
- Media: close the read-only cache database before opening a writer so uncached downloads work with WAL sidecars and no running sync. Thanks @stijnhoste (#524).
- Dependencies: refresh SQL parser and Google API/RPC modules after the 48-hour cooldown, retaining Go 1.27.0 and Node 24 minimums.

## 0.24.0 - 2026-10-21

- Send: quote file, voice, and sticker replies with stored text or media content, resolve phone/LID identities, and reject missing or unusable direct-chat quote targets before upload. Thanks @larskluge (#506).
- Send: use bounded high-resolution link-preview thumbnails by default; set `WACLI_LINKPREVIEW_SMALL=1` to restore inline-only thumbnails and the 300 KiB download cap. Thanks @samuba (#510).
- Send: report skipped previews and support explicit, strictly validated `WACLI_LINKPREVIEW_ALLOW_CIDRS` exceptions for trusted networks, preserving default SSRF denial and independent webhook permissions. Thanks @samuba (#509).
- Contacts: add delegated account contact saves and renames with required `--account-wide` consent and separate default-off `--phonebook` permission; mirror applied contact edits in order and retain recovery debt for incomplete batches. Thanks @nicolasbiondic and @muriloprataviera (#505, #500).
- Send: retain sync-compatible quoted display text and canonical reaction history for direct and delegated sends. Thanks @goutamadwant (#507, #503).

## 0.23.0 - 2026-10-20

- Security: build source, CI, Docker, and release artifacts with Go 1.27.3 to fix GO-2026-6809 while retaining the Go 1.27.0 source minimum.

- Windows: use a current-user-only named pipe for sync delegation, avoiding crashes and restart loops caused by inaccessible AF_UNIX socket files (#511).

- Dependencies: refresh WhatsApp protocol handling, utility and parser modules, SQLite WASM tooling, and pnpm 12.14.0 after the 48-hour cooldown, retaining Go 1.27.0 and Node 24 minimums.

- Dependencies: update x/exp after the 48-hour cooldown while retaining the Go 1.27.0 source minimum and Go 1.27.2 build toolchain.
- Sync: unarchive chats on eligible incoming messages when Keep chats archived is off, recover missing preferences on upgrade, and preserve newer unarchives across stale archive replays. Thanks @Luizssauro (#466).

- Known issues: back up your archive before upgrading; upgraded stores can repeat archive-state recovery on every sync start, and a failed full replay can discard saved app state (#501).

## 0.22.0 - 2026-10-16

**Highlights:** bounded message search context and cursor reads, a content-free incremental journal, safer sends and chat recovery, and five networking security fixes.

- Messages: add bounded chronological search context and exact local chat/contact name filters with explicit ambiguity errors.
- Messages: add bounded cursor reads for list, search, and export, with explicit archive invalidation and shared successful-sync freshness.
- Messages: add a content-free incremental journal, bounded drains, retention expiry, and identity reconciliation.
- Dependencies: update Go networking, crypto, terminal, protocol and parser modules, pnpm 12.13.0, and the dead-code checker after the 48-hour cooldown; fix five reachable x/net advisories while retaining Go and Node minimums.
- Chats: add an exact inbound mark-read boundary that preserves newer unread work through receipts, sync echoes, and recovery replay. Thanks @artemgetmann (#488).
- Chats: let `mark-read --receipts` clear local unread metadata when no eligible incoming message is stored, report the zero-receipt result as local-only, and preserve arrivals during the clear. Thanks @nicolasbiondic (#491).
- Media: reuse verified cached downloads and add bounded exact phone recovery through the running sync owner. Thanks @artemgetmann (#482).
- Send: avoid fresh message retries after ambiguous disconnects while retaining safe lookup and presence retries. Thanks @artemgetmann (#483).
- Send: retain native quote IDs and canonical sender identities in immediate text and attachment history, and save attachments under the canonical recipient. Thanks @artemgetmann (#485, #486).
- Messages: preserve exact raw text, captions, and edits, including surrounding whitespace. Thanks @artemgetmann (#484).
- Sync: count the first decoded group payload after a protocol placeholder once and preserve it across empty protocol replays without discarding explicit empty edits. Thanks @artemgetmann (#487).
- Chats: finish an app-state recovery the primary answers after the waiter timed out, persisting the late snapshot and clearing that attempt's replay markers. Thanks @nicolasbiondic (#489).
- Chats: on collections whose full sync is known not to verify, let chat-state writes proceed after an incremental sync instead of a failing full replay and a five-minute wait for the phone; only the pre-write attempt marker is cleared, while older recovery intents and each write's post-send intent are kept until a verified full replay or a primary recovery snapshot covers them. Thanks @nicolasbiondic (#490).
- Release: expose the shared workflow’s nonpublishing dry run for dependency and toolchain verification.

## 0.21.0 - 2026-10-11

**Highlights:** opt-in full-history pairing, live presence events, media retry filters, and Go standard-library security fixes.

- Auth: add opt-in full-history pairing and history day, per-chat, and size limits, with validation before creating named accounts. Thanks @zarmat99 (#442, #461).
- Presence: add contact subscriptions and presence/typing events, with bounded reconnect renewal and sync delegation. Thanks @zarmat99 (#451).
- Messages: retain per-recipient delivery/read receipts and expose counts in message queries, preserving identities through phone/LID reconciliation. Thanks @zarmat99 (#440).
