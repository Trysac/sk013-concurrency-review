# Concurrency Review Examples

Before and after examples for concurrency remediation.

### Go WaitGroup (SK013-R02)
- **Before**: `go func() { wg.Add(1); defer wg.Done() }()`
- **After**: `wg.Add(1); go func() { defer wg.Done() }()`

### Java ReentrantLock (SK013-R08)
- **Before**: `synchronized(lock) { http.send(); }`
- **After**: `lock.lock(); try { http.send(); } finally { lock.unlock(); }`

### C# Async Task (SK013-R11)
- **Before**: `public async void Load()`
- **After**: `public async Task LoadAsync()`
