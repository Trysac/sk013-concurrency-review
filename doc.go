// Package concurrencyreview provides deterministic static heuristic analysis
// for concurrency hazards in Go, Java/Kotlin (JVM), and C# source files.
//
// It detects goroutine leaks, WaitGroup misuse, missing defer Unlock, mutex
// value copies, loop variable capture before Go 1.22, time.After in loops,
// unsynchronized map writes in goroutines, virtual thread pinning in
// synchronized blocks, unclosed ExecutorService instances, inconsistent lock
// ordering, async void methods, synchronous blocking on tasks, and unobserved
// Task fire-and-forget calls.
package concurrencyreview
