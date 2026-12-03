# Usage Guide

`concurrency-review` is a deterministic, offline command-line tool that scans Go, Java/Kotlin (JVM), and C# source code for concurrency hazards.

## Commands

### `scan`

Scans one or more files or directories recursively.

```sh
concurrency-review scan <paths...> [--lang go|jvm|csharp|auto] [--format json|md]
```

#### Flags

- `--lang`, `-l`: Target language filter (`go`, `jvm`, `csharp`, or `auto`). Defaults to `auto`, which detects language by file extension (`.go`, `.java`, `.kt`, `.cs`).
- `--format`, `-f`: Output format (`json` or `md`). Defaults to `md`.

### `rules`

Prints the complete catalog of concurrency heuristic rules (`SK013-R01` through `SK013-R13`).

```sh
concurrency-review rules [--format md|json]
```

## Exit codes

| Exit code | Meaning |
|---|---|
| `0` | Scan completed with zero error-severity findings (or `rules` printed). |
| `1` | Scan completed and found at least one error-severity concurrency issue. |
| `2` | Invalid command, missing path, invalid flag, or I/O error. |

## Determinism and Safety Guarantees

- **No code execution**: Inspected files are parsed as text only; target code is never compiled or executed.
- **No network or environment access**: Runs completely offline without reading environment variables.
- **Byte-identical output**: Files and findings are sorted deterministically by file path, line number, and rule ID.
