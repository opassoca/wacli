# raw

Read when: probing WhatsApp protocol features that have no dedicated command (experimental).

## Commands

```bash
wacli raw namespaces
wacli raw iq --xmlns NS [--type get|set] [--to JID] [--content JSON]
wacli raw push-config
```

## Notes

- `raw namespaces` lists the 30 IQ namespaces found in the WhatsApp Android APK strings, with how wacli covers each.
- `raw iq` sends one IQ stanza and prints the response node as JSON (`tag`, `attrs`, `content`).
- `--content` is a node `{"tag":"x","attrs":{"k":"v"},"content":"text"|node|[nodes]}` or an array of nodes.
- `--type set` can change account state and is blocked by `--read-only`. Prefer `get` while exploring.
- Stanza shapes are not guaranteed. Test on a throwaway account first.

## Examples

```bash
wacli raw iq --xmlns privacy --type get --content '{"tag":"privacy"}'
wacli raw iq --xmlns w:biz:catalog --type get --content '{"tag":"product_catalog","attrs":{"jid":"5511999999999@s.whatsapp.net"}}'
```
