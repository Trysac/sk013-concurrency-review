# Concurrency Review Checklists (Lite)

Use these checklists alongside `scripts/scan.sh` to triage concurrent code in Go, Java/JVM, and C#.

## Go Checklist

- [ ] **SK013-R01 (Goroutine exit)**: Does every `go func()` containing a `for` loop select on `<-ctx.Done()` or a stop channel?
- [ ] **SK013-R02 (WaitGroup placement)**: Is `wg.Add(1)` called in the parent goroutine *before* `go func()`?
- [ ] **SK013-R03 (Defer Unlock)**: Is every `mu.Lock()` / `mu.RLock()` paired immediately with `defer mu.Unlock()` / `defer mu.RUnlock()`?
- [ ] **SK013-R04 (No Mutex copy)**: Are `sync.Mutex`, `sync.RWMutex`, and `sync.WaitGroup` always passed by pointer?
- [ ] **SK013-R05 (Loop capture)**: On Go < 1.22, are loop variables passed as explicit parameters to `go func(v T)(item)`?
- [ ] **SK013-R06 (Timer in loop)**: Are loops using `time.NewTimer` / `time.NewTicker` instead of allocating `time.After` on every iteration?
- [ ] **SK013-R07 (Map synchronization)**: Are concurrent map writes protected by a `sync.Mutex` or `sync.Map`?

## Java / JVM Checklist

- [ ] **SK013-R08 (Virtual thread pinning)**: Are `synchronized` blocks free of blocking I/O (`http.send`, socket reads, JDBC, `Thread.sleep`)? Replace with `ReentrantLock` when using Java 21+ virtual threads.
- [ ] **SK013-R09 (ExecutorService lifecycle)**: Is every `Executors.new*` pool closed via try-with-resources or `shutdown()` in a `finally` block?
- [ ] **SK013-R10 (Lock ordering)**: When acquiring multiple locks, are they always acquired in the exact same global order?

## C# Checklist

- [ ] **SK013-R11 (Avoid async void)**: Do all async methods return `Task` or `Task<T>` (except UI event handlers with `EventArgs`)?
- [ ] **SK013-R12 (No sync-over-async)**: Are `.Result`, `.Wait()`, and `.GetAwaiter().GetResult()` replaced with `await`?
- [ ] **SK013-R13 (Observe tasks)**: Is every `Task.Run` or `*Async()` call awaited or assigned for exception observation?
