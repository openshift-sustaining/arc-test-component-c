# arc-test-component-c (release-5.1)

SUSTAINING-3868 scenario: negative → positive after an automated close (flip).

This branch is the anchor for a two-step test **on the same branch**, so the
`vulnerability_id` does not change between runs:

1. **This commit** — **CVE-2024-45339**, glog **v1.2.4** (fixed), go 1.23, `glog.Info`.
   Expected: `arc:negative`, ARC closes as `Vulnerable Code not Present`, no AGS request.
2. **Second commit, added during testing** — bump glog to **v1.2.0** (vulnerable) and push.
   Re-run the analysis for the same tracker. Expected: `arc:positive` on an already
   `Closed`/`arc:complete` tracker, plus the escalation comment and an
   `arc:analysis-flip` admin task. ARC does not reopen it automatically.

