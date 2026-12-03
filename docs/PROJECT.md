# Project Record

## Objective

Review concurrency in Go, Java/JVM, and C# async: goroutine leaks, deadlocks, data races, `async void`, blocking calls, and pinned virtual threads. Use when reviewing concurrent code or debugging hangs.

## Scope

- **In scope**: Static heuristic analysis of Go, Java/Kotlin, and C# source files. CLI output in JSON and Markdown. Deterministic execution without network or subshell dependencies.
- **Out of scope**: Dynamic analysis, model checking, and Rust concurrency analysis (covered by other tools).

## Factory run sk013 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | google/gemini-4-argon | yes | 6395 | 39722 | 0 | 0 | 0.8200 |
| 2026-12-03 | fix-1 | google/gemini-3.8-flash | no | 129967 | 1218 | 0 | 533128 | 0.1420 |
| 2026-12-03 | fix-2 | google/gemini-3.8-flash | no | 562327 | 1609 | 0 | 704068 | 0.4806 |
| 2026-12-03 | fix-1 | google/gemini-3.8-flash | no | 47163 | 1277 | 0 | 121430 | 0.0493 |
| 2026-12-03 | audit | google/gemini-3.8-flash | no | 203684 | 939 | 0 | 691597 | 0.2082 |
| 2026-12-03 | docs | google/gemini-3.1-flash-lite | no | 5430 | 1035 | 0 | 0 | 0.0029 |

Total: $1.7030. Prices: vertex line, as measured by its adapter. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
