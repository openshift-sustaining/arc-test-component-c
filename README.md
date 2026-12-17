# arc-test-component-c (release-4.22)

SUSTAINING-3868 scenario: reachable, but the version cannot be parsed (pseudo-version).

- **CVE-2024-45338**, `golang.org/x/net` pinned to the pseudo-version
  `v0.65.1-0.20261210172343-c898d4958a2a`, go 1.26.0
- `main.go` imports `golang.org/x/net/html` and calls `html.Parse`, so the package is
  reachable
- Expected: **negative** (the pseudo-version sorts above the `0.33.0` fix), but ARC
  declines to close because it refuses to compare pseudo-versions and therefore cannot
  confirm `Vulnerable Code not Present`

