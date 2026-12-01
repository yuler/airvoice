# TODO

- [ ] pairs 可以记录多个, 左上角切换

## CLI startup version and dev binary

Running `airvoice` inside this repo resolves to `bin/airvoice` (`mise` dev task, and it precedes `~/.local/bin` on `PATH`). That checkout binary goes stale and silently shadows the installed release.

Observed 2026-11-28: `bin/airvoice` was 0.4.0 (built 2026-10-03, revision `3fa36dd`, dirty). It only accepts the pairing token as `?token=` on the WebSocket URL. Current iOS sends `Authorization: Bearer` and does not put the token in the query, so every rescan logged `ws rejected: invalid token`. The Desktop app (0.5.2) accepts Bearer and connected. The token in `~/.airvoice/settings.json` and on the QR was correct: the same process returned 101 for `?token=` and 401 for Bearer.

- [ ] Add a dev flag so a dev build is obvious and does not silently shadow the installed release.
- [ ] Highlight the version when the CLI starts, not only from `airvoice version`.
