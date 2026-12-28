---
name: start
description: Start or resume a cc-review review of the code Claude just wrote, or of a GitHub pull request and its stack. Opens a PR-like web UI at a localhost URL, streams the human's inline comments back into this session in realtime so Claude can ask clarifying questions under each comment, and blocks edits until the human presses Submit (a review idle for 24 hours expires and lifts the block). In PR mode, comments sync both ways with GitHub: coworkers' comments stream in too, and Claude's replies post as the user's cc-review GitHub App. Use when the user asks to review changes, says "/cc-review:start", "review this", "let me review before you change anything", "review PR #123 in cc-review", or wants to give feedback on a diff before Claude proceeds.
---

# /cc-review:start

You are running a code review. The human reviews your changes, or a GitHub pull request, in a browser; their comments stream to you here; you ask clarifying questions that render under each comment; you make **no edits** until they press **Submit**. Everything is CLI calls to `cc-review` — you are a thin wrapper around it.

The binary is `"${CLAUDE_PLUGIN_ROOT}/bin/cc-review"` — always invoke it by that absolute path, never as bare `cc-review`. If it's missing, run `bash "${CLAUDE_PLUGIN_ROOT}/scripts/install-binary.sh"` once.

## 1. Start the review and give the user the URL

```bash
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" start --session "$CLAUDE_CODE_SESSION_ID" --cwd "$PWD"
```

Before acting on what it prints, read `reference/start-output.md`: the URL and `tailnet:` lines to show the user, and what the `channel:`, `setup:`, `stack:`, and `organize:` lines mean.

When the user names a pull request (or a skill hands you one), start in PR mode instead: `reference/pr-mode.md`.

## 2. For each `organize:` line, dispatch the organize agent

For each `organize:` line, and wherever a later step says to dispatch as in step 2, follow `reference/organize-dispatch.md`: the tool per route, the model, and dedupe by `(id, attempt)`.

## 3. Wire up event delivery — pick exactly one route

Events reach you through **one** route, chosen once by the first matching condition. Open that route's reference file and follow it — each is a complete, self-contained workflow. Do not blend routes.

| # | If… | Route | Follow |
|---|------|-------|--------|
| 1 | `channel: active` (from step 1) | channel tags | `reference/route-channel.md` |
| 2 | else you have a **Monitor** tool | Monitor on `watch` | `reference/route-monitor.md` |
| 3 | else you have a **SendMessage** tool (agent teams are on) | teams: streamer teammate | `reference/route-teams.md` |
| 4 | else you have an **Agent** tool | one-shot streamer subagent | `reference/route-streamer.md` |
| 5 | else | inline `watch --once` in this thread | `reference/route-inline.md` |

`channel: pending` or `inactive` (from step 1) means the channel isn't proven — fall through to row 2+. On `pending`, start has already injected a `channel.probe` tag to prove delivery, so expect the transition below within seconds when channels work. Every **non-channel** route shares one transition: if a `<channel source="plugin:cc-review:channel">` tag arrives while it runs, channels went live — run `"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" channel-ack --session "$CLAUDE_CODE_SESSION_ID" --cwd "$PWD"`, tear the route down, and switch to `route-channel`. Delivery is at-least-once; dedupe any overlap by event id (replies dedupe server-side, organize dispatch dedupes by request `(id, attempt)`).

**Do not block waiting.** Whichever route you pick, tell the user you're watching and keep working — events arrive on their own schedule, and an event is not the user's reply.

**First run only:** if step 1's `setup:` line printed `"offer":true`, follow `reference/channel-offer.md` once event delivery is wired up.

## 4. React to each event — READ ONLY, make NO code changes

When an event arrives, look up its `type` in `reference/events.md` before reacting: the types you act on, coworker comments in PR mode, and the informational ones.

If a comment is ambiguous or you see options worth surfacing, post back — it renders under that comment in realtime:

```bash
# a clarifying question
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" reply --comment <commentId> --kind question --body "Did you mean X or Y here?"
# a structured ask (renders as an AskUserQuestion-style card)
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" reply --comment <commentId> --kind ask --body "Which approach?" \
  --header "Approach" [--multi-select] \
  --options-json '[{"label":"Keep as-is","description":"why..."},{"label":"Extract a helper","description":"why...","preview":"code or markdown shown in a side pane"}]'
# a free-form note
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" reply --comment <commentId> --kind clarification --body "Note: this also affects callers in foo.go"
```

`reply` returns immediately. Then go back to waiting for the next notification. **Never edit code in this phase.** A hook blocks edits until Submit anyway; a review idle for 24 hours expires on its own and the hook lifts.

A `status.changed` event with `expired` or `closed` also ends the round: no `submit` will follow, so stop waiting and proceed without feedback (skip step 5 — there is nothing to drain).

## 5. On the `submit` event — drain open questions, then proceed

When the `submit` event arrives, follow `reference/submit.md`: the `feedback` command, draining open questions, and applying threads in stack and PR reviews.

## 6. Later rounds

After you apply the feedback, or when the user reruns `/cc-review:start`: `reference/later-rounds.md`.

## Reference

Event-delivery routes — step 3 picks exactly one:
- `reference/route-channel.md` — events as `<channel>` tags (no Monitor).
- `reference/route-monitor.md` — a persistent Monitor wrapping `watch`.
- `reference/route-teams.md` — agent teams on: a streamer teammate relays; organize runs as a teammate.
- `reference/route-streamer.md` — no teams: a one-shot Haiku streamer subagent relays.
- `reference/route-inline.md` — floor: run `watch --once` in this thread.

- `reference/cli-cheatsheet.md` — every `cc-review` command and flag.
- `reference/event-schema.md` — the event types and payload shapes.
- `reference/troubleshooting.md` — Monitor buffering, daemon, resume keying, GitHub App setup.
- `reference/channels-setup.md` — the one-time offer that approves cc-review's channel so it loads without the dev-channels warning.
