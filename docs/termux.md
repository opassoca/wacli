# Termux notes (fork)

- Pair with `wacli auth import-baileys` to reuse a Baileys session, or `wacli auth` for a fresh link. Star and labels need the fresh link.
- Store lives in `~/.wacli`. Use `--lock-wait 30s` in scripts to avoid `LOCK` errors during sync.
- One sync round: `wacli sync --once --idle-exit 30s`.
- Install the binary by copying it to `$PREFIX/bin/wacli`. A symlink to the build folder breaks when the folder is cleaned.
- Go is not in the default Termux setup: `pkg install golang`, then build with `CGO_ENABLED=1 CGO_CFLAGS="-Wno-error=missing-braces" go build -tags sqlite_fts5 -o wacli ./cmd/wacli`.
- Audio transcription is done outside wacli, see claudeweb `docs/WACLI.md`.
