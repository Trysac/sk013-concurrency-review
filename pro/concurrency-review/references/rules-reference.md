# Concurrency Rules Reference (Pro)

Detailed before-and-after guides for all thirteen concurrency rules.

## SK013-R01: Goroutine with unbounded loop and no cancellation exit
- **Before**:
  ```go
  go func() {
      for {
          work()
      }
  }()
  ```
- **After**:
  ```go
  go func() {
      for {
          select {
          case <-ctx.Done():
              return
          default:
              work()
          }
      }
  }()
  ```

## SK013-R02: sync.WaitGroup.Add called inside goroutine
- **Before**:
  ```go
  go func() {
      wg.Add(1)
      defer wg.Done()
      work()
  }()
  ```
- **After**:
  ```go
  wg.Add(1)
  go func() {
      defer wg.Done()
      work()
  }()
  ```

## SK013-R03: Mutex Lock without matching defer Unlock
- **Before**:
  ```go
  mu.Lock()
  work()
  ```
- **After**:
  ```go
  mu.Lock()
  defer mu.Unlock()
  work()
  ```

## SK013-R04: sync.Mutex copied by value
- **Before**:
  ```go
  func worker(m sync.Mutex) { ... }
  ```
- **After**:
  ```go
  func worker(m *sync.Mutex) { ... }
  ```

## SK013-R05: Loop variable captured by goroutine with Go < 1.22
- **Before**:
  ```go
  for _, item := range items {
      go func() { fmt.Println(item) }()
  }
  ```
- **After**:
  ```go
  for _, item := range items {
      go func(v string) { fmt.Println(v) }(item)
  }
  ```

## SK013-R06: time.After inside a loop
- **Before**:
  ```go
  for {
      select {
      case <-time.After(time.Second):
      }
  }
  ```
- **After**:
  ```go
  timer := time.NewTimer(time.Second)
  defer timer.Stop()
  for {
      select {
      case <-timer.C:
          timer.Reset(time.Second)
      }
  }
  ```

## SK013-R07: Unsynchronized map write inside goroutine
- **Before**:
  ```go
  go func() { m["key"] = val }()
  ```
- **After**:
  ```go
  go func() {
      mu.Lock()
      defer mu.Unlock()
      m["key"] = val
  }()
  ```

## SK013-R08: Blocking I/O inside synchronized block (Virtual Thread pinning)
- **Before**:
  ```java
  synchronized(lock) {
      http.send();
  }
  ```
- **After**:
  ```java
  reentrantLock.lock();
  try {
      http.send();
  } finally {
      reentrantLock.unlock();
  }
  ```

## SK013-R09: ExecutorService created without shutdown or try-with-resources
- **Before**:
  ```java
  ExecutorService pool = Executors.newFixedThreadPool(4);
  pool.submit(runnable);
  ```
- **After**:
  ```java
  try (ExecutorService pool = Executors.newVirtualThreadPerTaskExecutor()) {
      pool.submit(runnable);
  }
  ```

## SK013-R10: Inconsistent lock acquisition order
- **Before**: Method 1 locks A then B; Method 2 locks B then A.
- **After**: Both methods consistently acquire lock A then lock B.

## SK013-R11: async void method outside UI event handler
- **Before**:
  ```csharp
  public async void LoadData() { await FetchAsync(); }
  ```
- **After**:
  ```csharp
  public async Task LoadDataAsync() { await FetchAsync(); }
  ```

## SK013-R12: Synchronous blocking on Task (.Result or .Wait())
- **Before**:
  ```csharp
  var res = task.Result;
  ```
- **After**:
  ```csharp
  var res = await task;
  ```

## SK013-R13: Unawaited or unobserved Task invocation
- **Before**:
  ```csharp
  Task.Run(() => DoWork());
  ```
- **After**:
  ```csharp
  await Task.Run(() => DoWork());
  ```
