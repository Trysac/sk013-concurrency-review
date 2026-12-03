# Concurrency Review Report

- **Date**: YYYY-MM-DD
- **Target**: `<repository-or-path>`
- **Total findings**: `<count>`

## Executive Summary

| Language | Errors | Warnings | Status |
|---|---|---|---|
| Go | 0 | 0 | Clean |
| Java/JVM | 0 | 0 | Clean |
| C# | 0 | 0 | Clean |

## Detailed Findings

| Rule | Severity | Location | Message | Recommended Action |
|---|---|---|---|---|
| SK013-R01 | Error | `path/to/file.go:line` | Description of issue | Add context cancellation exit |

## Verification & Next Steps

1. Reproduce with target-specific tooling (`go test -race`, `jcmd Thread.print`, dotTrace).
2. Apply minimal remediation.
3. Re-run `concurrency-review scan <paths...> --format md`.
