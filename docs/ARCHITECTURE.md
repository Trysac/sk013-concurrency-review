# Architecture

## Overview

`concurrency-review` is structured as a zero-dependency Go library (`package concurrencyreview`) and a thin CLI entry point (`cmd/concurrency-review/main.go`), paired with portable POSIX shell/awk skill packages (`skill/concurrency-review` and `pro/concurrency-review`).

## Components

1. **File Collector (`collectFiles`)**: Deterministic directory walker that filters `.go`, `.java`, `.kt`, and `.cs` files, skips build/VCS directories (`.git`, `vendor`, `node_modules`, `bin`, `obj`), and enforces `MaxFilesScanned` and `MaxFileSizeBytes` limits.
2. **Language Heuristic Analyzers (`analyzeGo`, `analyzeJVM`, `analyzeCSharp`)**:
   - Comment stripping preserves string literals while removing `//` line comments so commented-out code never triggers false positives.
   - Brace-scoped block extraction (`extractBraceBlock`) isolates goroutine bodies, loops, and `synchronized` blocks.
   - Module-aware Go version detection (`isGoPre122`) inspects `go.mod` to apply `SK013-R05` accurately.
3. **Formatter & CLI (`FormatReport`, `FormatRules`, `RunCLI`)**: Produces byte-identical JSON and Markdown reports with stable sorting by `(File, Line, RuleID)`.
