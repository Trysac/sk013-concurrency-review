# Concurrency Review Rules

Every finding produced by `concurrency-review` is marked as a **heuristic** (`"heuristic": true`). Static pattern analysis surfaces high-probability concurrency defects for human or agent triage, not formal proof.

## SK013-R01

- **What**: Goroutine runs an unbounded `for` loop without checking `ctx.Done()`, a stop channel, `return`, or `break`.
- **Why**: Goroutines without an exit path leak memory, stack frames, and CPU for the lifetime of the process.
- **Fix**: Pass `context.Context` and select on `<-ctx.Done()` to return cleanly.
- **Heuristic caveat**: Termination delegated inside a called helper function is not visible to local block inspection.

## SK013-R02

- **What**: `wg.Add(...)` is called inside the launched goroutine rather than before `go func(...)`.
- **Why**: `wg.Wait()` in the parent goroutine can execute before the child goroutine runs `wg.Add(1)`, causing premature completion or a `sync: WaitGroup is reused before previous Wait has returned` panic.
- **Fix**: Call `wg.Add(1)` in the parent goroutine immediately before the `go` statement.
- **Heuristic caveat**: Lexical check on `go func` blocks; indirect closures are not traced.

## SK013-R03

- **What**: `Lock()` or `RLock()` is called on a mutex without a matching `defer Unlock()` or `defer RUnlock()` in nearby scope.
- **Why**: Early returns or panics before a manual unlock leave the mutex permanently locked, deadlocking all waiters.
- **Fix**: Place `defer mu.Unlock()` immediately after `mu.Lock()`.
- **Heuristic caveat**: Intentionally short critical sections that unlock manually or across custom lock wrappers will trigger this heuristic.

## SK013-R04

- **What**: `sync.Mutex`, `sync.RWMutex`, or a struct embedding one is passed or assigned by value.
- **Why**: Copying a mutex copies its internal lock state and waiter semaphore, completely breaking mutual exclusion.
- **Fix**: Always pass `*sync.Mutex` or use pointer receivers `(s *MyStruct)`.
- **Heuristic caveat**: Only struct types declared in the same file or explicit `sync.Mutex` / `sync.RWMutex` types are recognized.

## SK013-R05

- **What**: Loop iteration variable is captured directly by a `go func()` closure when `go.mod` targets Go < 1.22 (or when no Go >= 1.22 directive is found).
- **Why**: Before Go 1.22, the loop variable is mutated in-place on every iteration, causing data races and making goroutines observe stale or final values.
- **Fix**: Pass the variable as a parameter `go func(v T) { ... }(item)` or upgrade `go.mod` to `go 1.22` or newer.
- **Heuristic caveat**: Checks `go.mod` in parent directories; if absent, defaults conservatively to pre-1.22 semantics.

## SK013-R06

- **What**: `time.After(...)` is called inside a `for` loop.
- **Why**: Each iteration allocates a `time.Timer` on the runtime heap that stays active until the timer expires, causing memory spikes in busy loops.
- **Fix**: Create `timer := time.NewTimer(d)` before the loop, `defer timer.Stop()`, and `timer.Reset(d)` when needed.
- **Heuristic caveat**: Low-frequency loops with tiny durations have minor impact, though `NewTimer` is still recommended.

## SK013-R07

- **What**: A goroutine writes to a map (`m[k] = v`) without acquiring a mutex lock inside the goroutine.
- **Why**: Concurrent map writes in Go trigger an uncatchable fatal runtime crash (`fatal error: concurrent map writes`).
- **Fix**: Guard map writes with `sync.Mutex` / `sync.RWMutex` or use `sync.Map`.
- **Heuristic caveat**: Maps owned exclusively by a single goroutine may match if named identically to shared maps.

## SK013-R08

- **What**: A `synchronized` block or method executes blocking I/O or `Thread.sleep` (`http.send()`, socket read, JDBC query).
- **Why**: On Java 21+ virtual threads, blocking inside `synchronized` pins the virtual thread to its OS carrier thread, starving the scheduler.
- **Fix**: Replace `synchronized` with `java.util.concurrent.locks.ReentrantLock`.
- **Heuristic caveat**: Matches common blocking I/O method names lexically.

## SK013-R09

- **What**: `Executors.new*` creates an `ExecutorService` without `shutdown()`, `shutdownNow()`, `close()`, or try-with-resources.
- **Why**: Non-daemon worker threads never terminate, leaking OS/virtual threads and preventing clean JVM exit.
- **Fix**: Use `try (ExecutorService pool = Executors.new...)` or call `pool.shutdown()` in a `finally` block.
- **Heuristic caveat**: Pools stored in fields and closed in a separate lifecycle method in another file may be flagged.

## SK013-R10

- **What**: Two locks are acquired in `(A -> B)` order in one block and `(B -> A)` order in another block.
- **Why**: Opposite lock acquisition order causes classic AB-BA circular-wait deadlocks when both methods run concurrently.
- **Fix**: Enforce a single consistent lock acquisition order across all code paths.
- **Heuristic caveat**: Compares lock variable names within the same file.

## SK013-R11

- **What**: A C# method is declared `async void` without an `(object sender, ...EventArgs e)` signature.
- **Why**: `async void` methods cannot be awaited, and unhandled exceptions crash the process.
- **Fix**: Change the signature to `async Task`.
- **Heuristic caveat**: Custom framework event delegates that do not follow the `EventArgs` naming convention may be flagged.

## SK013-R12

- **What**: C# code blocks synchronously on a task via `.Result`, `.Wait()`, or `.GetAwaiter().GetResult()`.
- **Why**: Sync-over-async causes deadlocks when a `SynchronizationContext` is present and starves the thread pool.
- **Fix**: Make the caller `async Task` and `await` the task.
- **Heuristic caveat**: Accessing `.Result` on an already-awaited task inside a synchronous callback still matches.

## SK013-R13

- **What**: `Task.Run(...)`, `Task.Factory.StartNew(...)`, or an `*Async(...)` method is called as a statement without `await`, `return`, or variable assignment.
- **Why**: Unobserved tasks swallow exceptions silently and execute without backpressure or lifecycle tracking.
- **Fix**: `await` the call or assign the returned `Task` and observe exceptions.
- **Heuristic caveat**: Intentional background fire-and-forget tasks with internal exception handling will match unless assigned to `_ = ...`.
