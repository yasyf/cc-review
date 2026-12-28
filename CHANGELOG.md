# Changelog

All notable changes to this project are documented here.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- cc-review's channel runs on its own toolless server, `channel`, which Claude Code starts as `cc-review mcp-channel --no-tools` from `PATH` with `CLAUDE_PLUGIN_ROOT` emptied, so its config is the same in every version and `/reload-plugins` leaves it running. The tools stay on the `cc-review` server under their old names, now `cc-review tools`. The channel server moves itself onto the newest installed cc-review once that one reports a newer release. A second `Stop` hook, `cc-review channel-check`, notices a channel that stopped in a session inside Orca and types `/mcp reconnect plugin:cc-review:channel` at its next idle prompt with an empty draft, at most once every 5 minutes. Review events now arrive as `<channel source="plugin:cc-review:channel">` tags. The `cc-review` binary must be on `PATH`, which the Homebrew cask puts there.
- A review framed in another page opens with `?embed=1` as the diff alone: no top bar, stack rail, header, tabs or file tree, scoped to the reviewed PR's section. The framing page drives it with `postMessage`: `cc-review:show` scrolls to a file, and `cc-review:say` adds a question for the review session or a comment on a file or a changed line, answered with `cc-review:said`. The review posts `cc-review:ready` with its files once it loads. The drive dashboard's PR card uses it.

### Changed

- The `/cc-review:start` skill's `SKILL.md` drops from 19,983 to 6,543 bytes, so a compaction that restores it costs less context. It keeps the commands, the no-edits rule and the route table; each step's detail moves word for word into its own `reference/` file (`start-output.md`, `pr-mode.md`, `organize-dispatch.md`, `channel-offer.md`, `events.md`, `submit.md`, `later-rounds.md`), named at the step that needs it.

### Fixed

- Grok CLI loads the plugin's hooks without the two `field 'async' is not supported` load errors on `SessionStart` and `UserPromptSubmit`. The plugin ships `.grok-plugin/plugin.json`, which Grok reads before `.claude-plugin/plugin.json`, pointing at `hooks/grok-hooks.json`: the same hooks without `async`, which Grok ignores and runs in the foreground anyway. Claude Code still reads `hooks/hooks.json` and runs both hooks async.
- A `--bg` session on a versioned Claude Code binary is its own window. Claude Code 2.1.335 runs such a session as `~/.local/share/claude/versions/2.1.335` under a `ClaudeCode.app/.../claude --bg-pty-host` process, and cc-interact's `procs.IsClaude` matched only a `claude` base name, so a review started in that session resolved the pty host as its window. cc-interact 0.46.1 matches the versioned binary and never a pty host. The bump also carries cc-interact 0.44.0, whose `EnsureCurrent` and `Stop` take no timeout and run on the daemon's transition budget, so the turn hooks no longer cut an upgrade off at 15 seconds.
- The `channel` MCP server starts the plugin's own `cc-review`. It ran `cc-review mcp-channel --no-tools` from `PATH`, which resolves to a copy outside the plugin, such as the Homebrew cask, so a plugin update that reached a session before that copy did could name a flag the copy rejected, and the server never started, as the codex plugin's channel did in nine sessions at its 1.16.0 update. The entry now runs `python3` with a launcher that reads Claude Code's `installed_plugins.json` and execs the newest `cc-review@cc-review` install's own `bin/cc-review`, so the binary always ships with the manifest that names its flags, and the entry still names no plugin version, so `/reload-plugins` keeps the server. The channel no longer needs `cc-review` on `PATH`. A merge that changes `plugin/.claude-plugin/plugin.json` now tags a release, as one changing the binary's sources does, so a manifest fix like this one reaches installs at its merge rather than at the next binary release; the release's own sync commit is now `chore(release): sync cc-review.binrun + manifest to v…`, which the release planner skips, so the sync tags no second release.
- A `claude --bg` session is its own window: cc-interact 0.42.1 matches a process titled `claude bg-spare`, so a review started in one `--bg` session no longer resolves to the `claude daemon run` process every `--bg` session shares. The same bump makes a later-started channel server replace an earlier one of its window (cc-interact 0.42.0), which before this fix would have replaced the channel of every other `--bg` session under the daemon.
- The store's schema fingerprint moves to cc-interact 0.42.1's core schema, which adds `directives.event_seq` and its index. cc-interact migrates a store recorded at the previous core schema in place, so reviews survive the upgrade.

### Security

- The build uses Go 1.26.12 and `golang.org/x/net` v0.64.0, which fix GO-2026-7049, GO-2026-7051 and GO-2026-7052 in `net/http` and `golang.org/x/net` that `govulncheck` reports on the GitHub client's requests.

## [0.46.3] - 2026-11-04

### Fixed

- A resumed session's channel reaches its window again: cc-interact 0.40.2 moves the channel onto the session's subject and leaves a live window's pid alone.

## [0.46.2] - 2026-11-03

### Changed

- A pull-request review of a native GitHub stack opens in about half the time: one read returns the whole stack instead of one read per pull request, merge bases of two commits are read once, and they are read together.
- The `organize` and `classify-batch` agents run on `claude-sonnet-5-5` whichever model dispatched them.

## [0.46.1] - 2026-11-03

### Security

- The review API's writes require `Content-Type: application/json`. A web page can send any other body type without a preflight, so a script on another port of the same host could otherwise have posted a comment or an AI request with its own text.
- A DNS-rebinding page can no longer read reviews through a trusted browser, from cc-interact 0.40.1's `Host` check.

## [0.46.0] - 2026-10-28

### Changed

- Any process running as your user can now connect to the cc-review daemon's socket. The daemon no longer checks a caller's code signature or team ID, and drain runs on the ordinary connection instead of a separate signed one. Each command that talks to the daemon starts sooner. It names its build by the version string instead of SHA-256-hashing the executable and the placed copy. It skips `launchctl print` when the daemon already serves this build, and it opens one connection instead of two. The first command after upgrading stops the old daemon with SIGTERM, because the old daemon speaks an older wire protocol.

## [0.45.0] - 2026-10-27

### Changed

- Opening a pull-request review checks which heads and merge bases the store already holds in one `git cat-file` run, points the pull-request refs in one `git update-ref --stdin`, fetches every absent merge base in one `git fetch`, and diffs the stack's sections in parallel. Each git process costs about 0.3 s on a Mac with endpoint-security agents, so a 4-PR stack used to spend seconds on per-section checks and diffs alone.

## [0.44.0] - 2026-10-27

### Changed

- `start --pr` reads a pull request's stack from GitHub in parallel: the pull request with the default branch, then the walks down and up the stack, then every section's merge base. A 4-PR stack used to make ten reads one after another.
- The pull-request store fetches every head it lacks in one `git fetch` instead of one per pull request, and points a head it already holds without fetching at all, so resuming an unchanged review makes no fetch.
- The review page's content-hashed assets are served gzipped with a one-year immutable cache, and `/api/session` is gzipped. Every open used to download the 1.4 MB bundle again, uncompressed, which cost over a second across the tailnet.

## [0.43.0] - 2026-10-27

### Changed

- A pull-request review reads GitHub once when it opens, then only while a browser has it open, instead of every 5 minutes for as long as it stays open. Opening the page reads at once unless the last read is under a minute old.
- Reads go through `ccx vcs gh`, which charges them to the machine's shared GitHub quota under the caller `cc-review` and, where a GitHub App is installed on the repository, spends the App's quota instead of yours. Comments, replies, resolves and submits still use your `gh auth token`. PR mode now needs `ccx` on `PATH`.
- When ccx refuses a read at its rate-limit floor, the poller waits until the reset time the refusal names; any other rate-limit refusal waits 5 minutes.

## [0.42.1] - 2026-10-27

### Fixed

- A cancelled fetch into the pull-request store stops git with SIGTERM, so git removes its lock files instead of leaving `shallow.lock` behind. A `shallow.lock` older than ten minutes is cleared before the next fetch. A killed fetch used to block every later pull-request review with "Unable to create shallow.lock" until someone deleted the file by hand.

## [0.42.0] - 2026-10-27

### Added

- `cc-review github sync pause|resume|status` pauses every pull-request review's GitHub poller until resumed. Starting or resuming a review still reads its pull request once. Use it when the GitHub quota is shared with tools that need it more.

## [0.41.2] - 2026-10-27

### Fixed

- GitHub's GraphQL rate-limit error, typed `RATE_LIMIT`, now counts as a rate limit. The poller's back-off never engaged before, so a review open in a browser kept querying every 15 seconds through an exhausted quota.
- Resuming a pull-request review while GitHub is rate-limiting reopens its latest version with a `stale:` line saying why, instead of failing.

### Changed

- A pull-request review open in a browser polls GitHub every minute instead of every 15 seconds, and the snapshot pages review threads 30 at a time, which cuts a 15-PR stack's query from 16 points to 5.

## [0.41.1] - 2026-10-27

### Fixed

- On screens under 900 px the file tree opens as a drawer over the diff and closes on a pick, a scrim tap or Escape, instead of a docked column that left a sliver for the code.

## [0.41.0] - 2026-10-27

### Changed

- A pull-request review polls GitHub every 15 seconds only while it is open in
  a browser, and every 5 minutes otherwise, where it used to poll every 15
  seconds whenever a Claude session's channel was attached and every 2 minutes
  idle. Each poll spends the user's GraphQL points, so a few dozen open reviews
  used to exhaust the hourly quota every other `gh` tool shares.
- Reviews of the same pull requests share one GitHub snapshot per poll
  interval, so a second review of a pull request adds no queries. A comment,
  reply, or resolve written through any review makes the next poll fetch
  afresh.

### Fixed

- A poller that GitHub answers as rate-limited waits the full 5 minutes before
  its next query, even with the review open, where it used to retry every 15
  seconds against the exhausted quota.

## [0.40.3] - 2026-10-27

### Fixed

- `start --pr` opens a pull request whose base branch no open pull request
  heads, such as a landed parent's branch or Graphite's `graphite-base/<n>`
  during a restack. The stack stops at that branch and the bottom section
  diffs against it, where it used to refuse with "which is the head of 0 open
  pull requests, not one". A base two open pull requests head is still refused.
- The build moves to `toolchain go1.26.10`, fixing GO-2026-6809 in
  `crypto/x509`.

## [0.40.2] - 2026-10-09

### Changed

- `start` reads the window's channel route from cc-interact v0.37.0's
  `Server.ChannelState`, which now owns the active/pending/inactive rules and
  the `channel.probe` handshake cc-review used to carry itself. The resolve-poll
  window for `pending` grows from 3 s to 10 s, twice cc-interact's 5 s poll
  ceiling, so a waiting channel no longer flickers to `inactive` between polls.
  The build moves to `toolchain go1.26.9` with `x/net` v0.60.0, fixing
  GO-2026-6611, GO-2026-6612, GO-2026-6613, and GO-2026-6617.

## [0.40.1] - 2026-10-07

### Fixed

- Local reviews render every file when your global git config sets
  `diff.mnemonicPrefix`, `diff.noprefix`, or `diff.relative`. Captured patches
  had carried `c/` and `i/` headers, bare paths, or paths cut down to the
  working directory, and the review UI failed those files with "invalid git
  diff header". cc-interact v0.36.2 pins `a/` and `b/` headers and
  repo-relative paths on every diff it captures.

## [0.40.0] - 2026-10-07

### Added

- A default picture for the GitHub App. GitHub has no API or manifest field for
  an App's logo, so after `cc-review github setup` creates the App, the browser
  lands on a daemon page before the install page. The page offers the
  cc-review owl, cropped for GitHub's circular avatar on an amber background,
  as a download, links to the App's settings page to upload it, and gives the
  matching badge background color, `#DD9040`. The page and the PNG are served
  on the tailnet too, guarded by a one-hour state from the callback. `setup`
  writes the PNG to `~/.cc-review/v1/github-app-logo.png` and prints its path
  on a new `logo:` line.

### Fixed

- The edit guard only blocks edits inside the repo under review. It looked up
  the review by the session's working directory, so a session whose working
  directory sat in a reviewed repo had every edit blocked, even in other repos
  and outside any repo. It now looks the review up by the repo that holds the
  edited file. This needs cc-interact v0.36.1.
- Opening a PR review no longer floods Claude's channel. `pr.updated` now
  reaches only the browser, like `comment.synced`, so PR bodies, checks, and
  reviewers stay out of Claude's context. The first sync of each PR imports
  the comments already on GitHub as a backfill: the review UI shows them all,
  and Claude gets one `pr.imported` summary instead of a `comment.created`
  each, delivered only when it lists open line comments from people.
  Comments that arrive later stream as before.
- Bot noise no longer reaches Claude. Every `[bot]` login, Graphite's stack
  and merge-activity comments, pr-reviewer summary and companion posts, and
  `<!-- ci-timing -->` reports
  are stored as `author: automation`, including the stack comment Graphite
  posts under the user's own token. Automated comments render collapsed,
  never reach Claude's channel, never count as open or unread, can't be
  edited or resolved, and stay out of the frozen feedback. A bot's reply in
  a person's thread stays in that thread as automation.
- `pr.updated` fires only when a PR's metadata changes, not when GitHub bumps
  `updatedAt` for a new comment.

## [0.39.0] - 2026-10-07

### Added

- Tailnet serving. When synckit's mesh state exists, the daemon also serves the
  review UI and API on its own tailnet addresses, so a review opens from any
  machine synckit trusts. `start` and `github setup` print a `tailnet:` URL
  next to the localhost one: https on the machine's MagicDNS name once
  `tailscale cert` mints a certificate, plain http on the bare machine name
  before that. Addresses that appear after the daemon boots are picked up
  within 30 seconds. `github setup` opened on a tailnet URL sends GitHub's
  callback back to that same address.

## [0.38.0] - 2026-10-07

### Added

- Pull request reviews. `cc-review start --pr <url|owner/name#N|#N|N>` opens a
  review of a GitHub pull request and the open stack around it, one section per
  PR, trunk-most first. The stack is read from GitHub's base and head branches,
  so a Graphite stack and a hand-built chain of PRs resolve the same way. None
  of the branches needs to be checked out, because diffs come from a blobless
  bare clone per repo under `~/.cc-review/v1/repos/`. `--open` opens the review in
  the browser after printing its URL, for local reviews too. A plain `start`
  resumes the window's PR review on the PRs' current heads.
- Two-way comment sync. Comments, replies, resolves, and body edits you make in
  a PR review post to GitHub with your `gh auth token`, and each one shows
  whether it is posting, synced, or failed, with Retry on a failure. A poller
  mirrors coworkers' threads, replies, resolves, and pushes back into the
  review, every 15 seconds while the review is watched and every 2 minutes
  otherwise. Both directions key every comment and reply by its GitHub node ID,
  so a thread never duplicates however often it round-trips. Submit asks for a
  verdict, Comment, Approve, or Request changes, plus an optional summary, and
  posts one GitHub review per PR in the stack.
- A per-user cc-review GitHub App for Claude's side of a PR review.
  `cc-review github setup [--org X]` creates it through GitHub's manifest flow
  and keeps its private key in the Keychain; `cc-review github status` reports
  the app and whether it is installed on the current repo. Claude's replies and
  comments post as the app, never as you, and the poller keeps the app's own
  comments off Claude's channel. Without the app, or without an install on the
  repo, Claude's writes fail with the setup command or the install URL instead
  of falling back to your token.
- A redesigned review UI on `@cc-interact/react` 0.5. A stack rail with one card
  per PR (CI, review state, unread threads, reviewed files) replaces the section
  banners, a PR header and a Conversation tab carry the PR's own discussion, and
  threads show each GitHub author. The landing page lists recent reviews. The
  UI gains a light, dark, and system theme, a unified/split diff toggle,
  Markdown comment bodies, and a resizable, collapsible sidebar.

### Changed

- **Upgrading wipes local review state.** The review database schema changes
  for pull request reviews. A review now records whether it tracks a GitHub pull
  request, comments and replies carry their GitHub link, author, and sync state,
  and each review caches its pull request metadata. The first daemon start after
  the upgrade archives the old database and opens a fresh one, so every local
  review from before the upgrade disappears from cc-review. Frozen feedback
  snapshots change shape too: each thread names its author, and older snapshots
  no longer load.

## [0.37.0] - 2026-09-30

### Added

- Linux amd64 support. The workspace keeps `cc-review supervise` running in the
  foreground so commands and hooks can lazily start and upgrade the daemon.
  `CC_REVIEW_HTTP_PORT` pins its loopback port, and `CC_REVIEW_URL` points printed
  review URLs at the desktop's forwarded port. Linux trusts processes with the
  same user ID, so any process running as you can impersonate the daemon; use it
  only on private single-user VMs.

## [0.36.0] - 2026-09-01

### Changed

- Turn recording is hybrid. With no review open a turn starts from the previous
  turn's closing tree instead of a fresh snapshot, so the prompt costs no git at
  all and the whole turn costs the two commands its Stop hook runs. With a review
  open both ends still snapshot, which is what keeps a bypassing write placeable.

  A turn chains only when the tip it would chain from still describes the tree.
  It snapshots instead when the previous turn was interrupted rather than closed,
  when another Claude window is mid-turn in the same repo, when the tip was
  written by the other version-control backend, and on the first turn in a repo
  or the first after a scratch sweep — a turn with no starting tree would void
  attribution for its entire version.
- An edit made between two turns now attributes to the turn that follows it
  instead of to nobody. Chaining leaves no untagged gap for it to fall into, so a
  line typed by hand between two prompts reads as the next turn's.
- The `SessionStart` and `UserPromptSubmit` hooks run async, off the prompt's
  critical path. `Stop` stays synchronous: it is what closes the turn, and Claude
  Code runs it to completion before accepting the next prompt, so turn-end can
  never race the turn-start that follows it. The `PreToolUse` edit guard stays
  synchronous too, since it denies by exiting 2.

### Removed

- The four `plugin/hooks/*.sh` wrappers. Each hook now invokes `bin/cc-review`
  directly — one exec fewer per hook, the edit guard included. The binary is a
  committed symlink, so the wrappers' `[ -x ]` fail-open guard never fired.

## [0.35.0] - 2026-08-26

### Changed

- Requires daemonkit v0.23.0, which moves every daemon's private state from
  `~/<Label>` to `~/.daemonkit/a/<Label>`, inside the hidden directory
  daemonkit already owns. `com.yasyf.cc-review` no longer cuts a directory
  straight into the user's home.

  There is no migration and no fallback read: the daemon comes up fresh under
  the new root and `~/com.yasyf.cc-review` stays where it lies, to be deleted
  by hand once the daemon is confirmed serving under the new root. cc-review
  sets an explicit log path, so its old directory is not recreated by launchd
  after deletion the way an agent relying on the default `daemon.log` would be.

  This release skips daemonkit v0.22.0's `~/.daemonkit/agents/<Label>`
  entirely, so upgrading to it leaves one stale directory rather than two.

## [0.34.1] - 2026-08-16

### Fixed

- `cc-review stop` left its LaunchAgent installed. Pin cc-interact v0.32.1:
  `Launcher.Stop` reused the Program-bearing identity `EnsureCurrent`
  converges on, so daemonkit's absence proof resolved
  `~/.daemonkit/bin/cc-review` — a copy only `Ensure` ever places. On a
  machine that never ensured this era the resolve failed with `resolve
  program … no such file or directory`, the call returned before the
  removal, and the surviving plist relaunched the daemon — the release that
  made `stop` a whole uninstall could not remove its own agent. Stop now runs
  through a `daemonkit.Daemon` that states no `Program`, daemonkit's own
  contract for a verb that renders no LaunchAgent and places nothing.

### Changed

- Pin daemonkit v0.21.4, which v0.32.1 requires. v0.21.2 splits Stop's
  observation off launchd state and holds its inventory gate vacuously for an
  unstated `Program`; on v0.21.1 the same call panicked.
- Build with `toolchain go1.26.6`. Five standard-library advisories land in
  code cc-review actually calls: `http.Server.Serve`,
  `tls.Conn.HandshakeContext`, and `asn1.Unmarshal` under the daemon's
  listener, and `http.Client.Do` and `url.URL.Parse` on the CLI path. All
  five are fixed in go1.26.6. The `go` directive stays at 1.26.5, so nothing
  downstream is forced up.

## [0.34.0] - 2026-08-03

### Removed

- Linux binaries. The release publishes only `darwin_amd64` and `darwin_arm64`,
  and the plugin descriptor pins those two platforms, so on Linux `cc-review`
  now stops with binrun's "no artifact for this platform" instead of installing
  a binary whose daemon could never start. The daemon registers a launchd
  LaunchAgent, so the Linux build never worked end to end; daemonkit v0.21 no
  longer compiles off darwin, which makes that explicit.

### Changed

- Pin cc-interact v0.32.0 and daemonkit v0.21.1: the `service`, `proc`, and
  `trust` packages collapse into a single `daemonkit.Daemon` value the launcher
  and the daemon both read, so cc-review's lifecycle identity — label, program,
  launchd restart policy, and every trust lane — is declared exactly once
  instead of three times. The control lane keeps the signed requirement it
  already had, and the lane that judges the process answering on the socket is
  now stated explicitly as the same-user waiver, which is what the old model
  enforced without saying so. The re-exec verifier child is gone: code identity
  is verified in-process against the kernel.
- The wire schema revs, so a v0.34.0 CLI and a v0.33.x daemon do not speak.
  Upgrading replaces both halves at once; a daemon left over from the old
  release is retired by `cc-review stop`.
- `cc-review stop` reports the same result whether or not a daemon was running,
  since the drain, the departure proof, and the LaunchAgent removal now happen
  under the lock that serializes every other lifecycle transition. Stopping an
  already-stopped daemon succeeds instead of reporting that none was running,
  and a LaunchAgent left by a pre-v0.34.0 release is removed by that same call.

## [0.33.3] - 2026-07-27

### Changed

- Pin daemonkit v0.20.9: every durable path derived from the user's home —
  the launchd plist directory, the stable program root, the artifact store —
  resolves through the passwd database instead of `$HOME`, so a helper
  installed under Homebrew postinstall's sandboxed temp HOME still registers
  against the real one; `launchctl` exit 5 is a permanent denial rather than a
  transient state to wait out, so bootstrap stops retrying it and names the
  plist path when it gives up; and controller startup recovery reconciles in a
  recovery mode that logs a failing desired agent as drift, so a persisted bad
  state can no longer wedge the install that would fix it.

## [0.33.2] - 2026-07-25

### Changed

- Pin daemonkit v0.20.6: daemon-context subprocesses inherit the daemon's
  `PATH`, so `claude`, `codex`, and `gh` resolve under launchd; `launchctl`
  exit 113 reads as not-loaded instead of hard-failing controller recovery and
  `Status`; and durable untrack moved out of the child settlement reserve, so
  a slow store can no longer terminalize a worker claim.

## [0.33.1] - 2026-07-24

### Changed

- The daemon's launchd agent registers at daemonkit's version-stable program
  path (`~/.daemonkit/bin/cc-review`) instead of the resolved Homebrew
  executable, and daemonkit v0.20.1 heals a stored registration whose old
  versioned binary path was deleted — a brew upgrade no longer wedges
  `cc-review start` with `validate live stored agent … no such file or
  directory`.

## [0.32.0] - 2026-07-24

### Changed

- Review URLs are now the bare 8-hex hash (`/s/e8f81820`) instead of embedding
  the sanitized branch name. Existing reviews keep their long slugs and still
  resolve.

### Fixed

- Deep links whose slug contains a dot (from a branch name like
  `claude_settings.json_…`) returned a bare 404 instead of serving the app.

## [0.31.2] - 2026-07-24

### Changed
- Pin cc-interact v0.30.1 and daemonkit v0.19.1 so terminalized worker claims
  tear down their owning daemon runtimes.

## [0.31.1] - 2026-07-24

### Changed
- Pin cc-interact v0.30.0 while retaining daemonkit v0.18.0 so the complete
  review runtime uses the current exact trust-verifier child contract.

## [0.31.0] - 2026-07-24

### Changed
- Pin cc-interact v0.29.0 and daemonkit v0.18.0, dispatch the disposable trust
  verifier before CLI startup, and prove that verifier exchange before the
  daemon accepts any session.

## [0.30.0] - 2026-07-24

### Changed
- Pin daemonkit v0.17.4 so daemon shutdown settles accepted-session terminal
  acknowledgements before closing transport ownership.

## [0.29.0] - 2026-07-24

### Changed
- Pin cc-interact v0.28.0 and daemonkit v0.17.2 so daemon business and
  in-process HTTP requests use the exact admitted publication graph.

## [0.28.0] - 2026-07-24

### Changed
- Pin cc-interact v0.25.0 and daemonkit v0.16.0 for the exact fleet-wide runtime hard cut.
- Persisted feedback, stores, and related JSON records now require their exact
  v1 identity, schema fingerprint, and closed field set; legacy or extended
  representations fail closed and are migrated manually at the hard cut.
- `plugin/scripts/install-binary.sh` is rendered from the canonical
  repo-bootstrap template (synced with plugin-template's `render.sh
  --sync-scripts`, provenance-stamped): a brew-installed binary wins, downloads
  land in the durable plugin data dir verified against the release
  `checksums.txt`, and `plugin/bin/cc-review` is only ever a symlink.
- Release builds stamp `version.Version` with the git tag (`{{ .Tag }}`
  instead of `{{ .Version }}`), and `--version` prints exactly that tag — one
  line, no commit suffix. Verbose surfaces keep the `tag (commit)` form via
  `version.String()`.
- The channel no longer pushes a `channel.hello` handshake at attach
  (cc-interact v0.1.5), so attaching to an existing review never wakes an idle
  Claude session. Delivery proof is now solicited: `start` on an
  attached-but-unproven window injects a one-shot, pid-targeted `channel.probe`
  frame — never persisted, so it cannot replay or reach the browser — which lands
  mid-turn where the skill acks it via `channel-ack`. `channel: pending` is the
  normal state until that first ack; `active` still requires the proven round
  trip. The MCP instructions and skill docs drop the handshake language.
- Channel setup now comes from cc-interact's hoisted `channelsetup` package:
  `--apply` no longer writes `~/.claude/settings.json` (that key never fed
  Claude's session channel gate), a machine whose managed settings list the
  plugin but leave `channelsEnabled` false is re-offered (delivery genuinely
  isn't on), and `setup-channels`'s three flags are now mutually exclusive
  instead of silently preferring `--apply`.

### Fixed
- A definitive cc-interact store schema mismatch now archives the wedged
  database and starts fresh instead of crash-looping the daemon.
- The old installer's freshness fast-path compared `--version` output against
  `v$VERSION`, but release builds printed `X.Y.Z (sha)` — stale release
  binaries were never refreshed. The canonical installer compares v-stripped
  and reprovisions stale releases.
- Local dev builds (pseudo-versions like `v0.12.1-0.20260617…+dirty`) matched
  the old installer's `v[0-9]*` arm and were clobbered by a re-download; the
  canonical arm order leaves dev builds alone.
- `plugin.json` version realigned to the latest release (0.19.1) so the
  pinned installer resolves an existing tag.
- The `setup-channels --apply` admin script no longer interpolates paths raw
  into the AppleScript/shell line (command injection via a hostile `$TMPDIR`).
- A wrong-typed `allowedChannelPlugins` in managed settings now errors instead
  of being silently clobbered.
- `vcs` snapshot diffs pass `--no-ext-diff` (via the cc-interact bump), so a
  configured external diff driver no longer corrupts snapshots.

## [0.24.0] - 2026-07-23

### Changed
- Repin cc-interact to v0.19.0. The composed v1 store now rejects any drift in
  the normalized live `sqlite_schema` object set or definitions before the
  daemon starts; there is no migration or repair path.

## [0.18.0]

### Changed
- Release via goreleaser instead of the hand-rolled workflow: the GitHub release
  still carries the bare `cc-review_<os>_<arch>` binaries the plugin downloads, and
  goreleaser now also publishes a Homebrew cask to `yasyf/homebrew-tap`
  (`brew install yasyf/tap/cc-review`). `plugin.json` version is realigned to the
  release tag so install-binary.sh stops re-downloading.

## [0.17.0]

Reviews now feed the cc-family's shared correction memory.

### Added
- On Submit, every inline comment thread is written to cc-transcript's shared
  corrections ledger via `cc-transcript corrections add` (source `cc-review`,
  origin `review`, anchor `review:<reviewID>:<commentID>`). Additive and
  best-effort — a shell-out failure is logged, never strands the frozen feedback.
  The cc-transcript binary is configurable via `CC_TRANSCRIPT_BIN`.
- The session id is persisted onto a review's version so a frozen review can
  anchor its corrections to its session.

### Changed
- The shared decision ledger table is renamed `decisions_v1` → `decisions`
  (vendored DDL byte-identical with cc-transcript v4.1.0). No in-place migration —
  delete `~/.cc-transcript/decisions.db*` and let it rebuild.

## [0.16.0]

The review UI learns the keyboard, and generated files get out of the way.
Lockfiles, vendored code, and generated sources now fold away by default —
peek-expandable, the way GitHub does it — so the diff that matters stands out.

### Added
- Keyboard shortcuts for the review UI: `j`/`k` move between files, `v` marks
  the current file Viewed and advances, `c` collapses or expands it, `n`/`p`
  jump between comments, and `?` opens a shortcuts overlay. A guarded global
  handler yields to text inputs and the Command Deck and never binds Cmd-K; the
  current file is tracked from scroll position and highlighted in place.
- Auto-collapse of generated and vendored files, badged and peek-expandable. A
  new daemon-side detector uses go-enry (a github-linguist port) to find
  unmarked generated/vendored files — lockfiles, minified output, `*.pb.go`,
  `vendor/`, `node_modules/` — and honors `.gitattributes`
  `linguist-generated`/`linguist-vendored` marks via `git check-attr`, where
  `=false` un-marks a file. The flags ride through `files_json` with no schema
  change.

### Changed
- The "Hide generated files" command and the new auto-collapse share one
  server-side definition of "generated"; the old client-side filename regex is
  gone.

## [0.15.0]

The AI bar becomes the Command Deck — a footer that reads the diff and offers
ranked one-tap actions instead of a blank input — and the organize agent streams
a live working phase as it goes. A `--channels` agent also learns in-band that
the channel handshake is status, not a request, so it no longer wakes to an
empty session and asks what to do.

### Added
- The Command Deck replaces the AI bar's blank footer: it reads the current diff
  and surfaces ranked one-tap chips split into an instant lane (file-state ops
  that run client-side and keep working while Claude is disconnected) and a
  Claude lane for semantic asks. Focus or Cmd-K opens an anchored menu with live
  glob preflight, recents, and keyboard nav. Result cards stream the working
  phase, deep-link change rows into the diff, fold in the `awaiting_input`
  answer, and offer one-click undo (server-side for agent edits, client-side for
  instant ops).
- A live working-phase label: the organize agent sets an optional free-text
  `phase` via `update_ai_request` (e.g. "reading 8 files…"), shown live on the
  request card and carried on `ai.request.updated` with no new event type.
- Channel-server instructions. The MCP channel now advertises `instructions` at
  initialize, so every `--channels` session — even one that never ran
  `/cc-review:start` — knows a `channel.hello` or `channel.changed` tag is a
  connection handshake, not a user request. The eager hello payload also carries
  a "system handshake; no reply needed" note as a backstop. (Requires
  cc-interact v0.1.4.)

### Changed
- The Command Deck drops the History popover and the stale-pending clock; the
  daemon already fails stranded requests.
- `ChapterFile.focus` is required on the wire (the daemon always serializes it),
  and the AI bar's answer form now shares the comment thread's Ask-options
  picker.

### Notes
- **Upgrading wipes local review state** (`~/.cc-review`) per the no-migrations
  policy: the `ai_requests` table gained a `phase` column, so the daemon
  recreates the database on its next start.

## [0.14.0]

Reviewers are now guided *within* each file, not just across files: per-file
"what to focus on" hints and per-line marks drive a gutter dot, a hover note,
and a graded dimming of mechanical noise. This release also carries the
organize agent's broader AI-bar powers — risk-batch flips, Claude-authored
annotations, a clarifying-question round-trip, and streamed, fanned-out
organization.

### Added
- Per-line review guidance. The organize agent emits, per file, a `focus` line
  (what to scrutinize and why it carries its risk, distinct from `rationale`'s
  why-here) and a `lines` array of new-side added-line ranges tagged `focus` or
  `mechanical` with a hover note. Focus lines get a gutter dot and a hover
  bubble; a three-tier opacity gradient leaves focus lines at full weight, dims
  untagged changes, and dims mechanical lines most. A "Focus mode" toggle (on by
  default) reverts the diff to full weight.
- `set_file_states_by_risk`: flip every file of a given risk to reviewed/hidden
  in one server-resolved call — the shortcut for "mark all mechanical changes as
  viewed".
- `annotate`: Claude-authored line marks — `highlight` (rendered on the
  attribution decoration path) or `comment` (reuses the comment pipeline,
  excluded from the submit gate so it never blocks the reviewer).
- AI-bar clarifying questions: a request can park on one question
  (`awaiting_input`); the reviewer answers in the AI bar and the request
  redispatches carrying the answer.
- `submit_organization` partial mode: stream chapters as they firm up; the final
  non-partial submit still enforces full file coverage.
- `cc-review:classify-batch` subagent so the organize agent fans a large diff out
  across parallel reviewers instead of bailing.

### Changed
- The organize agent never bails on volume: it trusts its own risk tags, fans
  out, streams every batch, and asks only on genuine intent ambiguity.
- The file tree sidebar dims and strikes through reviewed files.

### Notes
- **Upgrading wipes local review state** (`~/.cc-review`) per the no-migrations
  policy. The schema gained the annotations table and `ai_requests`
  question/answer/attempt columns; the daemon recreates the database on its next
  start. (Per-line focus data itself needs no schema change — it rides the
  existing organization JSON.)

## [0.13.0]

Event delivery is now a single decision tree with one reference file per route,
the no-Monitor fallback no longer idles or blocks organize dispatch, and
`get_review_files` can no longer overflow the tool-result limit on a large review.

### Added
- `cc-review watch --once` exits after the first event, so a background relay can
  deliver one event and relaunch from its cursor — replacing the fifo exit-per-event
  hack. (Requires cc-interact v0.1.2.)
- Event delivery is a decision tree (step 3 of `/cc-review:start`): channel tags, a
  Monitor, an agent-teams streamer teammate, a one-shot streamer subagent, or an
  inline watcher — each documented in its own `reference/route-*.md`.

### Changed
- `get_review_files` writes the full file list (`review_files_path`, JSONL) and the
  organization (`organization_path`, JSON) to disk and inlines only a small or
  filtered subset, so a large review never overflows the tool-result cap. New
  `status`/`reviewed`/`hidden` filters narrow the inline subset.
- On the agent-teams route, organize work runs as a `cc-review:organize` teammate
  rather than a background agent — an in-process team forbids the lead from spawning
  background agents.

### Fixed
- The Monitor-less fallback no longer goes idle or hits the Bash 10-minute timeout:
  the streamer relays via its completion result instead of a resident teammate,
  keeping the lead free to dispatch background organize agents.

## [0.12.0]

AI-bar requests submitted while no Claude session is attached are no longer
lost, and the event-delivery path is hardened against leaked watchers and
windows whose channel never proves out.

### Added
- Monitor-less event delivery: when the Claude window has no Monitor tool,
  `/cc-review:start` streams review events through a background streamer
  subagent instead. See `reference/monitor-fallback.md`.
- The channel server pushes a hello tag at attach, so a window's channel can
  prove `active` without waiting for the first human comment.

### Fixed
- Orphaned AI-bar requests recover: `/cc-review:start` re-offers every request
  still open on the current version — the system organize plus any human
  AI-bar prompts that arrived while no session was attached — so a freshly
  attached session dispatches each. A request left pending past ten minutes is
  failed by the daemon, so the UI never shows a permanently stuck "queued" chip.
- `cc-review watch` exits when its Claude window dies, so a leaked watcher no
  longer holds the shared event cursor or drains undelivered events; stream
  cursor writes now fail loud instead of silently replaying the backlog later.
- The reorganizing banner is scoped to system organize requests only.

## [0.11.0]

Ends the daemon version war: concurrent sessions pinned to different cached
plugin versions no longer kill and respawn the shared daemon on every turn
boundary.

### Fixed
- Newest-wins eviction: only a strictly newer binary replaces a running
  daemon; older clients accept a newer daemon instead of evicting it. Dev
  builds rank newest, so `task dev-daemon` still takes over a release daemon.
- The daemon rebinds its previously published HTTP port when free, and no
  longer deletes `http.json` on shutdown — review URLs survive daemon swaps,
  upgrades, and crashes.
- `channel.changed` connectivity flips are delivered to the browser only
  (the Claude-connected dot); the `channel` and `watch` consumer streams
  filter them, so they never reach the agent's context.

### Added
- `~/.cc-review/daemon.log`: lazily spawned daemons append stdout/stderr
  there, so a daemon death is diagnosable after the fact.

## [0.10.0]

cc-review joins the cc-family session-activity platform. **Upgrading wipes
local review state** (`~/.cc-review`) per the no-migrations policy.

### Added
- Gate decisions are durable: every guard-edit verdict writes an
  `allow`/`block` row (tool name + RFC 8785 content digest) to the shared
  cc-family ledger at `~/.cc-transcript/decisions.db`, dual-written with
  captain-hook and readable by any miner.
- Bypass detection by subtraction: a locked-review turn whose tree changed
  beyond what gate-allowed tool calls and slice-visible Bash calls explain
  lands a `bypass-detected` note with `changed_files`/`attributed_files`.
- `cc-review export activity --session <uuid>`: the `cc-review.activity/1`
  JSON contract (integer-ms turns, version-dimensioned attributions) consumed
  by cc-transcript's Python reader.
- `GET /api/turns/{id}/provenance` + an Activity sidebar tab: per-turn
  hook/gate decision rows with action chips, and lazy tool-call provenance
  fetched via `cc-transcript slice` (degrades cleanly when absent).
- `internal/digest`: the cross-language tool digest (RFC 8785 + sha256),
  conformance-gated by the fixture corpus generated from cc-transcript.

### Removed
- `turns.transcript_path` / `turns.transcript_offset` (written, never read) —
  turn provenance is keyed by session UUID + time window.

## [0.36.1] - 2026-09-15

### Fixed

- **Fix hook failures caused by conflicting binrun versions.** The shim now
  pins binrun v0.6.1 and installs it at `~/.daemonkit/binrun/<tag>/binrun`,
  so plugins pinning different tags no longer replace each other's runner. It
  checks `BINRUN_BIN`, the per-tag runner, then `binrun` on PATH before a
  one-time download verified with SHA-256. The shim no longer reads or writes
  `~/.daemonkit/bin/binrun`. Plugin binary behavior is unchanged.

## [0.9.0] - 2026-06-12

### Changed
- The one-time channel-approval offer no longer requires the session to
  descend from a `--dangerously-load-development-channels` launch. `start`'s
  `setup:` line (and `setup-channels --check`) offers whenever no marker
  exists and the channel is not yet approved, so release installs and
  Monitor-only sessions are asked too.

## [0.8.0] - 2026-06-11

### Changed
- `start`'s channel line is three-state: `channel: pending` until this window's
  channel is proven — the first delivered `<channel>` tag acknowledged via the
  hidden `cc-review channel-ack` — `active` only afterward, and `inactive` with
  no channel consumer. Fixes the false `channel: active` when Claude Code
  rejects channels, which skipped the Monitor and left no event route at all.

### Fixed
- An unchanged resume no longer strands an open organize request from a dead
  session: the still-open request is re-offered in `start`'s `organize:` line
  (same id), or closed when the latest version is already organized — clearing
  the stuck QUEUED chip.

## [0.7.1] - 2026-06-11

### Fixed
- Adding an inline comment no longer leaves a second draft composer holding
  the same text below the new thread. The composer previously waited for a
  mutate-level callback to close, but the `comment.created` SSE event shifts
  its index-keyed annotation portal and remounts it, dropping that callback.
  It now closes eagerly on submit, like the reply box.

## [0.7.0] - 2026-06-11

### Added
- Per-turn change attribution: `UserPromptSubmit`/`Stop` plugin hooks record
  every Claude turn as a pair of working-tree snapshots, using a persistent
  scratch index and private object dir for git and native working-copy
  snapshotting for jj. Each review version maps its added lines to the turn
  that wrote them; manual edits between turns stay untagged.
- The diff UI draws a colored attribution strip per turn, with a toolbar
  legend and a hover popover showing the turn's prompt excerpt and timestamp.
  Clicking a legend chip focuses that turn and dims the rest.
- The session payload gains `turns` and `attributions`. Turn rows store light
  pointers (tree OIDs and a transcript path plus byte offset) with a capped
  inline prompt excerpt; per-repo snapshot scratch state sweeps itself once no
  turn remains inside the 14-day attribution window.
- Stack-ranked living todo view replaces the risk mode: chapters rank by
  remaining work, with rank semantics and re-rank dispatch for the organize
  agent.

The new `turns` and `turn_attributions` tables are additive; restarting the
daemon (`cc-review stop`) applies them to an existing `~/.cc-review`.

## [0.6.0] - 2026-06-11

### Added
- The daemon carries the chapter organization forward when a new version's
  per-file diff fingerprints exactly match the last organized one: chapters
  appear instantly, stranded organize requests close, and no organize agent
  is dispatched.
- `get_review_files` returns the latest organization annotated per file
  (`changed`/`moved`/`removed`; absent = unchanged) plus `new_paths`, so the
  organize agent rebuilds incrementally and AI-bar reorganizes see the live
  organization.
- Per-review pinned diff base with trunk fallback: fingerprints stay stable
  across mid-review commits.
- Starlight docs site with UI screenshots, deployed to GitHub Pages; README
  rewritten as a front door.

### Changed
- Plugin renamed from `review` to `cc-review`: the skill is now `/cc-review:start`,
  the channel id is `plugin:cc-review@cc-review`, and the MCP tool prefix is
  `mcp__plugin_cc-review_cc-review__*`. No more collision with the builtin
  `/review` skill.
- `cc-review start` eagerly prints `setup:` and `organize:` lines, so the skill
  no longer spends a second turn on `setup-channels --check`.
- Organize work moved out of the `/review:organize` skill into a
  `cc-review:organize` plugin agent dispatched in the background, keeping the
  main session free of chapter-building context.
- File-change fingerprints hash file modes, so a `chmod`-only edit counts as
  a change for review-state and organization carry.

Migration: `/plugin uninstall review@cc-review`, then
`/plugin install cc-review@cc-review`, relaunch with
`plugin:cc-review@cc-review`, and `rm -rf ~/.cc-review` — the stale
managed-settings entry and marker would otherwise suppress the setup re-offer.

## [0.5.0] - 2026-06-10

### Added
- Managed reviews: per-file reviewed/hidden states, AI requests from the web
  UI's AI bar, and chapter organization with per-file risk.

## [0.4.0] - 2026-06-10

### Added
- Per-window review ownership and jj snapshot support behind auto-detection.

## [0.2.0] - 2026-06-10

### Added
- Reviews follow the human across Claude session rotation: the SessionStart hook
  and `start` reparent the repo's open review to the current session, with the
  full binding history in a new append-only `review_sessions` table. The edit
  guard, `feedback`, and `status` keep working after a resume/continue.
- Version-skew eviction: every user-facing command verifies the daemon's build
  version and replaces a stale daemon (graceful shutdown, then SIGKILL of the
  exact socket peer). Live event streams refresh their connection and survive
  the upgrade.
- `start` prints `channel: active|inactive`; the skill skips the Monitor when
  the MCP channel is already streaming the review, ending double delivery.

### Removed
- `cc-review start --resume` — adopting the repo's open review is now the
  default; `--new` still forces a fresh review.

## [0.1.2] - 2026-06-10

### Fixed
- Channel server resolves the repo's open review even when spawned under a
  sibling session id.

## [0.1.1] - 2026-06-10

### Fixed
- Declare `claude/channel` under `capabilities.experimental` so Claude Code
  registers the channel.

## [0.1.0] - 2026-06-10

### Added
- Initial release: `/review:start` skill, PR-like web UI, Monitor + MCP channel
  streaming, append-only SQLite history, edit guard, release-asset binaries.

[0.36.1]: https://github.com/yasyf/cc-review/compare/v0.36.0...v0.36.1
[0.36.0]: https://github.com/yasyf/cc-review/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/yasyf/cc-review/compare/v0.34.1...v0.35.0
[0.34.1]: https://github.com/yasyf/cc-review/compare/v0.34.0...v0.34.1
[0.34.0]: https://github.com/yasyf/cc-review/compare/v0.33.3...v0.34.0
[0.33.3]: https://github.com/yasyf/cc-review/compare/v0.33.2...v0.33.3
[0.33.2]: https://github.com/yasyf/cc-review/compare/v0.33.1...v0.33.2
[0.33.1]: https://github.com/yasyf/cc-review/compare/v0.32.0...v0.33.1
[0.31.2]: https://github.com/yasyf/cc-review/compare/v0.31.1...v0.31.2
[0.31.1]: https://github.com/yasyf/cc-review/compare/v0.31.0...v0.31.1
[0.31.0]: https://github.com/yasyf/cc-review/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/yasyf/cc-review/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/yasyf/cc-review/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/yasyf/cc-review/compare/v0.27.0...v0.28.0
[0.24.0]: https://github.com/yasyf/cc-review/compare/v0.23.0...v0.24.0
[0.6.0]: https://github.com/yasyf/cc-review/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/yasyf/cc-review/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/yasyf/cc-review/compare/v0.2.0...v0.4.0
[0.2.0]: https://github.com/yasyf/cc-review/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/yasyf/cc-review/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/yasyf/cc-review/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/yasyf/cc-review/releases/tag/v0.1.0
