---
name: concurrency-review
description: "Review concurrency in Go, Java/JVM and C# async: goroutine leaks, deadlocks, data races, async void, blocking calls and pinned virtual threads. Use when reviewing concurrent code or debugging hangs."
metadata:
  version: "1.0.0"
---

# Concurrency Review (Lite)

Systematic static heuristic workflow for reviewing concurrent code in Go, Java/Kotlin (JVM), and C# without executing untrusted code.

## When to Use

Activate this skill when the user asks to:
- Review concurrency, thread safety, or async patterns in Go, Java/Kotlin, or C#.
- Diagnose a deadlock, hang, or blocked service.
- Investigate goroutine leaks or data races.
- Migrate Java code to virtual threads or clean up C# `async void` / `.Result` blocking calls.

## When NOT to use

- Proving the absence of races: run the Go race detector (`go test -race`), Java thread sanitizers or load tests; this review is static.
- Rust async code on Tokio: use rust-async-tokio.
- Distributed concurrency such as duplicate message delivery or double processing across services: use outbox-idempotency.
- Timeouts, retries and circuit breakers between services: use resilience-review.
- Languages other than Go, JVM languages and C#: the patterns do not cover them.

## Agent Flow

1. **Detect languages by extension**: Identify `.go`, `.java`, `.kt`, and `.cs` files in the target paths.
2. **Run the scanner**:
   - If the `concurrency-review` CLI is installed, run `concurrency-review scan <paths...> --lang auto --format md`.
   - Otherwise, run the bundled POSIX script without building the CLI:
     ```sh
     sh skill/concurrency-review/scripts/scan.sh <paths...>
     ```
3. **Classify each finding**: Read the surrounding source lines and classify each heuristic finding as **confirmed**, **suspicious**, or **false positive**.
4. **Suggest reproduction for Go**: Recommend running `go test -race ./...` and provide a small unit test that reproduces the race or leak.
5. **Propose the minimal fix**: Suggest the smallest safe change (`context.Context` cancellation, `wg.Add(1)` before `go`, `defer mu.Unlock()`, `ReentrantLock` for virtual threads, `async Task` and `await`).
6. **Re-run the scan**: Verify the finding is resolved and the scanner exits with code `0`.
7. **Emit severity report**: Present findings grouped by severity, clearly noting heuristic status.

## Running the Bundled Script (Lite)

The Lite script (`skill/concurrency-review/scripts/scan.sh`) requires only POSIX `sh` and `awk`. It checks the core Lite rules (`SK013-R02`, `SK013-R03`, `SK013-R11`, `SK013-R12`) and prints `file:line: RULE message`:

```sh
sh skill/concurrency-review/scripts/scan.sh path/to/code
```

Exit codes:
- `0`: No findings.
- `1`: One or more findings detected.
- `2`: Usage error (missing arguments or unreadable path).

See `references/checklists.md` for language-specific review checklists.
