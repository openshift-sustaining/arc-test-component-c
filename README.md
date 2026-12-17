# arc-test-component-c (release-5.0)

SUSTAINING-3868 scenario: a `replace` directive overrides the required version.

- **CVE-2024-45339**, requires glog **v1.2.0** (vulnerable) but replaces it with
  **v1.2.4** (fixed), go 1.22
- `main.go` calls `glog.Info`
- Expected: **negative**; ARC judges the effective version from `ReplaceVersion`, closes
  as `Vulnerable Code not Present`, and does not send an AGS request

