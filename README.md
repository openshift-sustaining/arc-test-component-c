# arc-test-component-c (release-4.20)

SUSTAINING-3868 scenario: pure negative with reflection and unsafe present.

- **CVE-2024-45339**, glog **v1.2.4** (fixed), go 1.23
- `main.go` imports `reflect` and `unsafe` and calls `glog.Info`
- Expected: **negative** with `reflect=true` and `unsafe=true`, so the tracker carries
  `arc:negative:reflect-unsafe-detected`; ARC does **not** close it and **does** send the
  AGS request

