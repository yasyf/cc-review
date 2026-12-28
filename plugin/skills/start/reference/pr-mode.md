# PR mode

When the user names a pull request (a URL, `owner/name#N`, `#N`, or a bare number), or a skill such as `open-pr` hands you one, add `--pr` and `--open`:

```bash
"${CLAUDE_PLUGIN_ROOT}/bin/cc-review" start --session "$CLAUDE_CODE_SESSION_ID" --cwd "$PWD" --pr <url|owner/name#N|#N> --open
```

`--open` opens the review URL in the browser after printing it; it works for local reviews too. `--pr` and `--base` are mutually exclusive. A bare `#N` or `N` resolves the repo from the cwd's `origin`. PR mode loads the PR's whole stack from GitHub, so the cwd doesn't need the branches checked out. The output prints no `stack:` line; it gains a `pr:` line after `setup:`, and the `setup:` JSON may carry a `github` key:

```
setup: {"offer":<bool>,"reason":"<string>","github":"<what Claude's GitHub replies still need>"}
pr: <owner>/<name>#<N> (stack: #<a> #<b> #<c>)
```

`pr:` names the PR you pointed at and every PR in its stack, trunk-most first. The review has one section per PR, each diffed against its parent PR (the bottom one against trunk), and no pending section; a comment's `branch` is its PR's head branch.

Parse the `setup:` JSON and read `github`. Absent means the user's cc-review GitHub App is ready and your replies post. Otherwise, it holds what's missing: the command `cc-review github setup` (no App yet), the App's install URL (not installed on this repo), or an error message from the check. Show it to the user verbatim: until they act on it, your replies in this review fail. An org repo's install waits on an org owner's approval. The channel offer's `offer` and `reason` keys in the same line work exactly as in a local review.

If `start --pr` fails with `review <slug> is not a review of <owner>/<name>#<N>; pass --new to start one`, this window already has a different review open; rerun with `--new`.
