# concurrency-review

Deterministic static heuristic reviewer for concurrency hazards in Go (`.go`), Java/Kotlin (`.java`, `.kt`), and C# (`.cs`).

## Install

```sh
go install github.com/Trysac/sk013-concurrency-review/cmd/concurrency-review@latest
```

## Use it in an agent

The skill is the folder `skill/concurrency-review/`. Copy it to where your agent looks for skills; for Claude Code:

```sh
git clone --depth 1 https://github.com/Trysac/sk013-concurrency-review.git
mkdir -p ~/.claude/skills
cp -r sk013-concurrency-review/skill/concurrency-review ~/.claude/skills/
```

Start a new session and ask for the task ("Review the concurrency in this package.") or call it by name: `/concurrency-review`.

## Usage

```go
package main
import (
	"fmt"
	"github.com/Trysac/sk013-concurrency-review/pkg/concurrencyreview"
)
func main() {
	findings, _ := concurrencyreview.AnalyzeSource("main.go", []byte("func f(){ go func(){ wg.Add(1) }() }"), concurrencyreview.LangGo)
	fmt.Printf("Found rule: %s", findings[0].RuleID)
}
```

Scan files and emit reports:
```sh
concurrency-review scan ./src --lang go --format md
```

## Exit codes

- 0: Success (no findings of error severity).
- 1: Findings detected (error severity).
- 2: Usage error (invalid flags, path, or unsupported language).

## API Summary

- `AnalyzeSource(filename string, content []byte, lang Language) ([]Finding, error)`: Performs static heuristic analysis.
- `LangGo`, `LangJVM`, `LangCSharp`: Supported language targets.
- Limits: Max 10,000 files, max 2MiB per file.

## Why not golangci-lint?

`golangci-lint` is a heavy dependency; `concurrency-review` is a zero-dependency Go library designed for agent-assisted flows, focused strictly on concurrency heuristics.

[Security Policy](docs/SECURITY.md)
