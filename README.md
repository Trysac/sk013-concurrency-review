# concurrency-review

[![Go Reference](https://pkg.go.dev/badge/github.com/Trysac/sk013-concurrency-review.svg)](https://pkg.go.dev/github.com/Trysac/sk013-concurrency-review)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![CI](https://github.com/Trysac/sk013-concurrency-review/actions/workflows/ci.yml/badge.svg)](https://github.com/Trysac/sk013-concurrency-review/actions/workflows/ci.yml)

Review concurrency in Go, Java/JVM and C# async: goroutine leaks, deadlocks, data races, async void, blocking calls and pinned virtual threads. Use when reviewing concurrent code or debugging hangs

## Problem

Describe in two or three sentences the concrete problem this utility solves, who hits it, and what
they do today without it. Replace this paragraph when the first real feature lands.

## Install

```sh
go get github.com/Trysac/sk013-concurrency-review
```

Requires Go 1.23 or newer. No dependencies outside the standard library.

## Usage

```go
package main

import (
	"errors"
	"fmt"

	"github.com/Trysac/sk013-concurrency-review"
)

func main() {
	// Normalize trims surrounding whitespace and lower-cases the text.
	out, _ := concurrencyreview.Normalize("  Hello World ")
	fmt.Println(out) // -> "hello world"

	// Blank input is rejected explicitly instead of returning an empty string.
	if _, err := concurrencyreview.Normalize("   "); errors.Is(err, concurrencyreview.ErrBlank) {
		fmt.Println("rejected:", err)
	}
}
```

## Documentation

- [Architecture](docs/ARCHITECTURE.md) and [decisions](docs/decisions/)
- [Testing](docs/TESTING.md) and [security](docs/SECURITY.md)
- [Project record](docs/PROJECT.md) and [stack](docs/STACK.md)
- [Changelog](CHANGELOG.md) and [contributing guide](CONTRIBUTING.md)

## License

[MIT](LICENSE) (c) 2026 Miguel Gomez
