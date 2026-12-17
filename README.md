# arc-test-component-c (release-4.21)

SUSTAINING-3868 scenario: the affected package is present but nothing reachable uses an
affected symbol (the ASK-2 shape: an entry can exist with an empty `Symbols` list).

- **CVE-2024-45339**, glog **v1.2.4** (fixed), go 1.23
- `main.go` imports glog but calls only `glog.Flush`, which is not in the advisory's
  affected symbols
- Expected: **negative**; no reachable affected symbol, so ARC closes it as
  `Vulnerable Code not in Execute Path`

