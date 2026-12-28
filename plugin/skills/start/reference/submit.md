# On `submit`

The submit signal is the Monitor's final line on `route-monitor`, a channel tag whose `type` is `submit` on `route-channel`, or a relayed line whose `type` is `submit` on the teams/streamer/inline routes — after which you stop the streamer teammate (teams) or simply stop re-spawning/relaunching the watcher. Now:

```bash
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" feedback --session "$CLAUDE_CODE_SESSION_ID" --cwd "$PWD"
```

This prints the frozen feedback JSON: `threads` (every comment + the back-and-forth) and `open_questions` (your questions the human didn't answer in the UI). Each thread and open question carries `branch` and `pending` — the stack section that owns the commented hunk. Check `pending` first: when it is true, `branch` is empty and the fix belongs to the working tree. Each thread also carries `version_number`: one below the feedback's `version` is a thread stranded by a mid-round version bump — apply it too, but re-check its line anchors against the current diff before editing. Asks the human already answered in the web UI arrived earlier as `comment.updated` events — the ask reply carries `answered: true` and `askAnswer` — and are not in `open_questions`; don't re-ask them. For each open question, ask the human via **AskUserQuestion** (≤4 per call; loop if there are more). When the entry carries `ask`, map it 1:1 onto AskUserQuestion — the field names match: `question` is the question text, `ask.header` the header, `ask.options[].label`/`description` the options, `ask.multiSelect` the multiSelect (absent means false), and an option's `preview` the option preview. Write the pick back:

```bash
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" reply --answer-to <replyId> --select "<label>" [--select "<label>"] [--other "<free text>"] [--notes "<note>"]
```

For a plain `question` entry (no `ask`), write back free text instead:

```bash
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" reply --answer-to <replyId> --answer "<the human's answer>"
```

**Only after the open questions are drained do you make code changes.** Apply the feedback from `threads` (and the answers) to the code. In a stack review, group threads by `branch` first. Threads with `pending: true` sit on uncommitted working-tree hunks — fix them directly, as always. Threads on a committed branch belong to that branch's commits: apply each group on its owning branch (`gt modify` there, or edit and `gt absorb`) and restack, working trunk-most first so each fix carries up the stack. The `graphite` skill has the gt mechanics.

In a PR review, `threads` mixes the human's comments with coworkers' (`author: "remote"`); apply both. Group them by `branch`, the head branch of the PR each thread sits on, and fix each group on that branch, trunk-most first. Check the branch out locally first if it isn't already. Then push it the way the repo pushes:

- **Graphite repo:** `gt checkout <branch>`, edit, `gt modify`, and push the stack with `ccx vcs stack submit` (or `gt submit --stack` without ccx).
- **Plain git:** commit on the branch, rebase each child PR's branch onto it, and push them all.

Once the pushes land, run `start --pr <same PR>` again to open the next round on the moved heads. While a PR review is open, the daemon also captures a new version on its own when a head moves; after Submit it never reopens the review, so the rerun is what starts round two.
