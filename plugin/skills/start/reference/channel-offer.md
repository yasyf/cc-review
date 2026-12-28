# First run only: offer to approve the channel

The `setup:` line from step 1 is the offer check. If it printed `"offer":true`, once event delivery is wired up and you're idle — **don't block the review on it** — ask the user via **AskUserQuestion**: approve cc-review as a Claude channel? It goes on the approved allowlist in managed settings (one macOS admin-password prompt), so `--channels` launches load it with no dev-channels warning.

- **Yes** — run `"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" setup-channels --apply` (a password dialog appears). Then tell them: launch with `--channels plugin:cc-review@cc-review` (replacing `--dangerously-load-development-channels plugin:cc-review@cc-review` if they used it) — same channel, no warning.
- **No** — run `"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" setup-channels --decline`.

Asked once either way. If `offer` is false, skip silently — `reason` says why. See `reference/channels-setup.md`.
