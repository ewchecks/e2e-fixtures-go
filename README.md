# e2e-fixtures-go

**Deliberately vulnerable. Do not use.** Test fixture for exploit-remediate's end-to-end tests: its Go
dependencies are pinned to versions with known, exploited vulnerabilities so that scanners, Dependabot and
the remediation service have something real to find and fix. The e2e resets `main` to the vulnerable baseline
with a normal commit before each run.
trigger dec 10 12:54pm
