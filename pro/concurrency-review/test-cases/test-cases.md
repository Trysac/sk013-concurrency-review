# Concurrency Review Test Cases

Inputs with expected findings for verification.

### Case 1: Goroutine leak (SK013-R01)
- Input: `go func() { for { work() } }()`
- Expected: Finding `SK013-R01`

### Case 2: WaitGroup race (SK013-R02)
- Input: `go func() { wg.Add(1) }()`
- Expected: Finding `SK013-R02`

### Case 3: Missing unlock (SK013-R03)
- Input: `mu.Lock(); work()`
- Expected: Finding `SK013-R03`
