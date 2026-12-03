# Deterministic lexical and brace-scoped static heuristics for multi-language concurrency review

Status: accepted (generated, pending human review)

## Context

Developers and coding agents need to detect concurrency hazards in Go, Java/Kotlin, and C# deterministically, offline, without executing untrusted code or pulling external parser dependencies.

## Decision

Implement a zero-dependency Go analyzer and CLI backed by comment-stripped, brace-scoped lexical rules for SK013-R01 through SK013-R13, paired with POSIX sh/awk scripts for the Lite and Pro skill packs.

## Consequences

The CLI and skill scripts run deterministically across platforms with zero network or environment access, producing byte-identical JSON and Markdown reports while explicitly marking findings as heuristics.
