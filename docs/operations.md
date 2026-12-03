# Scheduled operations

Paseo: coordination checkout, America/New_York.
| Job | Schedule | Agent | Prompt |
| --- | --- | --- | --- |
| Develop | 00:00, then every 3 hours | GPT-6 Sol/medium | `Run $develop for this repository.` |
| Backlog | 10:30 daily | GPT-6 Sol/medium | `Run $backlog for this repository.` |
| Retro | 13:30 Sunday | GPT-6 Astra/xhigh | `Run $retro for this repository.` |
Require clean `main`/`origin/main`, recursive pins (`doctor`);
stale jobs use `base-sync`. Claim Ready, draft PR, squash-merge evaluated
head. Managed-document/source-trigger heads need exact audit, fresh read-only Curator
after remediation. Use `go tool workflowctl claim publish`; renew if needed.
Recovered `--integrate`: checked `pr open` under live marker lease; renew
after fixed-remote publication. Preserve no-PR worktrees; archive
expired PR-free claims; escalate expired PRs.
Claim resume:
`go tool workflowctl claim resume ISSUE --expected-head SHA --run-id RUN --handoff-comment COMMENT-ID --acknowledge-needs-human [--unpublished-local-head SHA] [--integrate] [--dry-run]`.
Archived sibling: current claimant runs `go tool workflowctl claim release-archived ISSUE --run-id RUN --expected-head SHA [--dry-run]`; exact clean/unlocked proof including submodules preserves refs/comments.
PR resume: `go tool workflowctl pr resume PR --expected-head SHA --acknowledge-needs-human [--dry-run]`.
Agent/checkout/transport/challenge failures retryable. Three
authenticated Examiner `fail` receipts add `needs-human`/Backlog. Write
blocker/evidence Markdown; run
`go tool workflowctl handoff ISSUE --body-file FILE --needs-human`; it proves
OPEN/Project identity, applies `needs-human`/Backlog, then posts last.
Reread incomplete/ambiguous phases.
Resume binds handoff/run/head, lease, no-PR, Project. Unpublished renews remotely; `--integrate` preserves merge.
Clean no-source/no-PR covers all PR/pull-request/workflow-path mentions; exceptions are issue-scoped.
Head labels: one full SHA. Same-run markers: exact messages, unchanged trees,
single parent, valid refs to oldest acquisition lease. Reject source-bearing
markers/merges/malformed refs; intervening source commits/different leases allowed.
Dirty handoff: `# Dirty no-PR claim handoff: issue #N`, blank, then `Run:`,
`Original claim head:`, `Current claim head:`, `Fixed branch:`, `Local branch:`,
`Worktree:`, `Preserved state SHA-256:` with backticked values; both heads equal
`--expected-head`; end `No source commit or PR was published.` and LF.
`claim resume-state` seals index/tracked/nonignored-untracked bytes; rechecks before mutation. Initial recovery requires OPEN+needs-human+Backlog; unpublished claims retain it until integration. Verified retries may be Picked without needs-human; no-source reconciles after renewal.
`sync` updates Project status; fetches claim refs; leaves `main`/submodules.
Complete ordered Project pages precede status edits/pick selection/health reports.
`base-sync` fast-forwards `main`, checks out recorded recursive submodule pins;
never resets/rebases/stashes/discards. Run-local refs inventory-only.
Retain checked `pr open` URL or verify open fixed-branch PR. Use
`.agents/skills/develop/SKILL.md` for metadata. Freeze exact REST
base for signals/audit/evidence; avoid `origin/main`/merge-base.
`no-relevant-target`/`not-measured` are valid; fuzz measures health, not conformance.
Before evidence/challenge/finish, match REST base/head, recompute signals,
compare canonical JSON, preserve non-owned PR bytes, use exact `pending`/
`evidence-ready` records. Challenge/finish bind exact REST base/head, audit,
Curator, current-state triggers, and body/evidence digests.
Challenges/comments/records immutable.
`go tool workflowctl evaluation resolve PR --challenge ID --reason-file FILE`
records no-verdict after expiry or REST-proven changed head without receipt;
it binds both heads, grants no merge authority. Fresh Examiners reject stale/
malformed/caller-selected results; equivalent receipts form rounds; passes authorize merge.
Cleanup verifies packet-scoped ownership, preserves ambiguous/unrelated refs;
`claim prune ISSUE` requires merged proof. Finish/recovery
use SHA-bound REST and exact GitHub-effective references. Pass `pr finish` a
plain-text problem/outcome/rationale/invariants summary outside the repository:
UTF-8, non-empty, <=8 KiB, LF-only, no surrounding/trailing whitespace, controls,
format/separator characters, generated claim trailers, or PR metadata.
