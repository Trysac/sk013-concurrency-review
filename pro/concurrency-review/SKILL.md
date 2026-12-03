---
name: concurrency-review
description: "Review concurrency in Go, Java/JVM and C# async: goroutine leaks, deadlocks, data races, async void, blocking calls and pinned virtual threads. Use when reviewing concurrent code or debugging hangs."
---

# Concurrency Review PRO

Production-grade concurrency review skill covering Go, Java/JVM, and C# async.

## When to Use

- Reviewing concurrent code or designing multi-threaded workflows.
- Diagnosing deadlocks, service freezes, or process hangs.
- Troubleshooting goroutine leaks, CPU spikes, or memory bloat.
- Migrating JVM applications to virtual threads (Project Loom).
- Auditing C# codebases for `async void` or sync-over-async blocking.

## Comprehensive Agent Flow

1. Detect target languages from file extensions (`.go`, `.java`, `.kt`, `.cs`).
2. Run automated scan:
   `concurrency-review scan <paths...> --format md`
3. Classify findings into confirmed bugs, suspicious patterns, or documented intentional designs.
4. For Go: reproduce race conditions with `go test -race` and check runtime goroutine dumps.
5. For JVM: identify carrier thread pinning under Java 21+ virtual threads via `-Djdk.tracePinnedThreads=full` or `jcmd <pid> Thread.print`.
6. For C#: eliminate sync-over-async deadlocks (`.Result`, `.Wait()`, `GetAwaiter().GetResult()`) by propagating `async Task` end-to-end.
7. Apply minimal targeted remediation and verify that re-scanning reports zero errors.
