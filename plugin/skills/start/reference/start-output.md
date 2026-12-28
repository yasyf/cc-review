# What `start` prints

It prints, in order:

```
http://127.0.0.1:<port>/s/<hash>
tailnet: <url>
channel: active|pending|inactive
setup: {"offer":<bool>,"reason":"<string>"}
stack: {"trunk":"<branch>","branches":["<branch>","<branch>"]}
organize: {"id":"<n>","source":"system","prompt":"Organize this review into chapters and rate per-file risk.","status":"pending","summary":"","unmatched":[],"changes":[],"createdAt":"<RFC3339 UTC>","updatedAt":"<RFC3339 UTC>"}
```

Zero or more `tailnet:` lines follow the URL when synckit's mesh trust is on and the daemon serves its tailnet addresses: the same review, reachable from any trusted machine on the tailnet. Show them to the user alongside the URL.

The `stack:` line appears only in a Graphite-tracked repo (auto-detected): the review is a **stack review** whose diff is one section per listed branch — each diffed against its parent — plus a pending section for the uncommitted working tree. Comments arrive tagged with the branch they land on, which is what step 5's apply flow keys on.

There can be **zero or more** `organize:` lines — one per request still open on the current version. The first is usually the system organize (`source: "system"`), present when a new version needs organizing or an unchanged resume finds the latest version still unorganized. The rest, `source: "user"`, are the human's AI-bar prompts that were submitted while no live session was attached and so never ran — the daemon re-offers each here so this freshly attached session dispatches it. A new version identical to the last organized one, whose organization the daemon carries forward itself, omits the system organize but still re-offers any open user request. **Show the URL to the user verbatim** and tell them to open it and leave inline comments, then press **Submit** when done.
