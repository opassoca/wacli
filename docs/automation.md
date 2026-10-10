# automation

Read when: running bots, rules, dashboards, a local API or media export on top of wacli.

## Commands

```bash
wacli block|unblock <phone|jid>
wacli blocklist
wacli send text --to X --message M --live-check
wacli monitor [--rules FILE] [--since 10m] [--poll 2s] [--dry-run]
wacli autoreply --rules FILE [--dry-run]
wacli media sync --to DIR [--type T] [--since 168h] [--rclone REMOTE:path] [--dry-run]
wacli dashboard [--once] [--refresh 2s] [--lines 15]
wacli ai draft --to X [--context 20] [--instruction S] [--send]
wacli serve --token T [--listen 127.0.0.1:8088] [--allow-remote]
wacli auth import-baileys --from DIR [--dry-run] [--force]
wacli --proxy socks5://host:port <command>
```

## Rules file (monitor, autoreply)

```yaml
rules:
  - name: ausente
    match: "^(oi|ola)"      # case-insensitive regex on the text
    groups: false            # true = groups only, false = direct chats only
    chats: []                # restrict to chat JIDs
    senders: []              # restrict to sender JIDs
    reply: "Estou ausente."  # autoreply only
    exec: "notify-send \"$WACLI_TEXT\""  # env: WACLI_RULE/CHAT/SENDER/TEXT/ID, 30s timeout
    cooldown: 1h             # per chat
```

## Notes

- `monitor` and `autoreply` poll the store: keep `wacli sync --follow` running. Replies and `ai --send` go through that process.
- `autoreply` never replies to `status@broadcast`, other broadcasts or channels.
- `media sync` writes `<chat>_<jid>/<type>/<msgid>_<file>`; existing files are skipped.
- `serve` needs `--token` (or `WACLI_SERVE_TOKEN`), binds to loopback unless `--allow-remote`. Endpoints: `/health /chats /messages /search`, `POST /send`.
- `ai draft` reads `WACLI_AI_KEY`, `WACLI_AI_MODEL`, `WACLI_AI_BASE_URL` (any OpenAI-compatible API). The chat text is sent to that provider.
- `import-baileys` imports the device identity only; Signal sessions and prekeys regenerate. Stop the Baileys bot before running wacli.
- `--proxy` / `WACLI_PROXY` accepts `socks5://` or `http(s)://`.
