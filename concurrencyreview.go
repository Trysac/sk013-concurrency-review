package concurrencyreview

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Limits enforced on untrusted inputs.
const (
	MaxFileSizeBytes = 2 * 1024 * 1024 // 2 MiB per source file
	MaxFilesScanned  = 10000           // Maximum files in a single scan
)

// ErrorCode identifies a stable machine-readable error class.
type ErrorCode string

const (
	ErrCodeInvalidUsage  ErrorCode = "INVALID_USAGE"
	ErrCodeInputTooLarge ErrorCode = "INPUT_TOO_LARGE"
	ErrCodeIO            ErrorCode = "IO_ERROR"
)

// Error is the base typed error returned by concurrencyreview.
type Error struct {
	Code    ErrorCode
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("concurrencyreview [%s]: %s", e.Code, e.Message)
}

func newError(code ErrorCode, msg string) *Error {
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return &Error{Code: code, Message: msg}
}

// Sentinel errors for errors.Is checks.
var (
	ErrInvalidUsage  = newError(ErrCodeInvalidUsage, "invalid command usage or flags")
	ErrInputTooLarge = newError(ErrCodeInputTooLarge, "input exceeds size or file count limit")
)

// Is identifies whether target matches the ErrorCode of e.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Language represents the target language family.
type Language string

const (
	LangAuto   Language = "auto"
	LangGo     Language = "go"
	LangJVM    Language = "jvm"
	LangCSharp Language = "csharp"
)

// Format represents the output serialization format.
type Format string

const (
	FormatJSON     Format = "json"
	FormatMarkdown Format = "md"
)

// Severity represents the severity level of a finding.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Rule describes a concurrency heuristic rule.
type Rule struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Language Language `json:"language"`
	Severity Severity `json:"severity"`
	What     string   `json:"what"`
	Why      string   `json:"why"`
	Fix      string   `json:"fix"`
	Caveat   string   `json:"caveat"`
}

// Finding represents a single heuristic finding in a source file.
type Finding struct {
	RuleID     string   `json:"rule_id"`
	Severity   Severity `json:"severity"`
	Language   Language `json:"language"`
	File       string   `json:"file"`
	Line       int      `json:"line"`
	Snippet    string   `json:"snippet"`
	Message    string   `json:"message"`
	Suggestion string   `json:"suggestion"`
	Heuristic  bool     `json:"heuristic"`
}

// Report contains the deterministic scan results.
type Report struct {
	Findings []Finding `json:"findings"`
	Summary  Summary   `json:"summary"`
}

// Summary aggregates finding counts.
type Summary struct {
	FilesScanned int `json:"files_scanned"`
	Total        int `json:"total"`
	Errors       int `json:"errors"`
	Warnings     int `json:"warnings"`
}

// ScanOptions configures a scan run.
type ScanOptions struct {
	Paths    []string
	Language Language
}

var allRules = []Rule{
	{
		ID:       "SK013-R01",
		Title:    "Goroutine with unbounded loop and no cancellation exit",
		Language: LangGo,
		Severity: SeverityError,
		What:     "A goroutine runs an infinite or unbounded for-loop without checking ctx.Done(), a stop channel, or returning.",
		Why:      "Goroutines without an exit path leak memory and CPU for the lifetime of the process.",
		Fix:      "Pass a context.Context or done channel and select on <-ctx.Done() to return cleanly.",
		Caveat:   "Heuristic check on local goroutine block; termination delegated to a helper function may not be visible.",
	},
	{
		ID:       "SK013-R02",
		Title:    "sync.WaitGroup.Add called inside goroutine",
		Language: LangGo,
		Severity: SeverityError,
		What:     "wg.Add(...) is invoked inside the launched goroutine body rather than before the go statement.",
		Why:      "wg.Wait() can execute before the goroutine runs wg.Add, causing premature return or a WaitGroup reuse panic.",
		Fix:      "Call wg.Add(1) in the parent goroutine immediately before the go statement.",
		Caveat:   "Heuristic lexical block check; nested closures passed to synchronous runners with the name go are ignored, but complex aliasing may be missed.",
	},
	{
		ID:       "SK013-R03",
		Title:    "Mutex Lock/RLock without matching defer Unlock/RUnlock",
		Language: LangGo,
		Severity: SeverityError,
		What:     "A mutex Lock() or RLock() is acquired without a corresponding Unlock() or RUnlock() in the function scope.",
		Why:      "Missing unlocks or early returns/panics before manual unlock cause permanent deadlocks.",
		Fix:      "Add defer mu.Unlock() (or defer mu.RUnlock()) immediately after acquiring the lock, or ensure every exit path unlocks.",
		Caveat:   "Heuristic scope check; intentionally held locks across helper methods (e.g., custom lock wrappers) trigger this warning.",
	},
	{
		ID:       "SK013-R04",
		Title:    "sync.Mutex or sync.RWMutex copied by value",
		Language: LangGo,
		Severity: SeverityError,
		What:     "A sync.Mutex, sync.RWMutex, or sync.WaitGroup is passed by value as a parameter or receiver, or assigned by value.",
		Why:      "Copying synchronization primitives duplicates internal state and breaks mutual exclusion completely.",
		Fix:      "Pass a pointer (*sync.Mutex, *sync.RWMutex, *sync.WaitGroup) or use a pointer receiver on structs embedding them.",
		Caveat:   "Heuristic signature and assignment check; struct types defined in other files without local declaration are not resolved.",
	},
	{
		ID:       "SK013-R05",
		Title:    "Loop variable captured by goroutine with Go < 1.22",
		Language: LangGo,
		Severity: SeverityError,
		What:     "A goroutine closure inside a for-loop references the loop iteration variable directly when go.mod targets Go < 1.22 (or when no go.mod >= 1.22 is present).",
		Why:      "Prior to Go 1.22, loop variables have a single instance per loop, causing data races and all goroutines observing the final iteration value.",
		Fix:      "Pass the loop variable as an explicit argument to go func(v T)(item) or shadow it before launching the goroutine, or upgrade go.mod to >= 1.22.",
		Caveat:   "Heuristic check reading nearby go.mod; if go.mod is missing, it conservatively flags unpassed loop variables.",
	},
	{
		ID:       "SK013-R06",
		Title:    "time.After used inside a loop",
		Language: LangGo,
		Severity: SeverityError,
		What:     "time.After(...) is allocated inside a for-loop (commonly in a select statement).",
		Why:      "Each time.After call allocates a new underlying time.Timer that is not garbage-collected until it fires, leaking memory under high throughput.",
		Fix:      "Create a time.NewTimer or time.NewTicker outside the loop, stop it with defer, and Reset it when needed.",
		Caveat:   "Heuristic loop check; very slow loops with tiny timeouts may tolerate time.After, though NewTimer is always safer.",
	},
	{
		ID:       "SK013-R07",
		Title:    "Unsynchronized map write inside a goroutine",
		Language: LangGo,
		Severity: SeverityError,
		What:     "A goroutine writes to a map (m[k] = v) without acquiring a Mutex/RWMutex lock in the goroutine body.",
		Why:      "Concurrent map writes in Go trigger an unrecoverable runtime fatal error (concurrent map writes).",
		Fix:      "Protect map writes with a sync.Mutex / sync.RWMutex or use sync.Map.",
		Caveat:   "Heuristic intra-goroutine check; maps created exclusively inside the goroutine and never shared are not distinguished if named like outer variables.",
	},
	{
		ID:       "SK013-R08",
		Title:    "Blocking I/O inside synchronized block or method (Virtual Thread pinning)",
		Language: LangJVM,
		Severity: SeverityError,
		What:     "A synchronized block or method performs blocking I/O or sleep (e.g., http.send, Thread.sleep, Socket, InputStream.read, JDBC execute).",
		Why:      "In Java 21+ virtual threads, blocking inside synchronized pins the carrier OS thread, starving the ForkJoinPool and causing severe throughput drops or deadlocks.",
		Fix:      "Replace synchronized with java.util.concurrent.locks.ReentrantLock around blocking I/O operations.",
		Caveat:   "Heuristic pattern match on common blocking calls inside synchronized blocks.",
	},
	{
		ID:       "SK013-R09",
		Title:    "ExecutorService created without shutdown or try-with-resources",
		Language: LangJVM,
		Severity: SeverityError,
		What:     "An ExecutorService is instantiated via Executors.new* without calling shutdown(), shutdownNow(), close(), or using try-with-resources.",
		Why:      "Non-daemon pool threads remain alive indefinitely, preventing JVM shutdown and leaking native threads.",
		Fix:      "Use try-with-resources (Java 19+ ExecutorService implements AutoCloseable) or call shutdown()/shutdownNow() in a finally block.",
		Caveat:   "Heuristic file-level check; lifecycle managed by a DI container in another class is not tracked.",
	},
	{
		ID:       "SK013-R10",
		Title:    "Inconsistent nested lock acquisition order",
		Language: LangJVM,
		Severity: SeverityError,
		What:     "Two locks (synchronized(a) { synchronized(b) } or lockA.lock(); lockB.lock()) are acquired in opposite orders within the same file.",
		Why:      "Acquiring lock A then B in one thread and lock B then A in another is the classic Coffman circular-wait deadlock.",
		Fix:      "Enforce a strict global lock ordering (e.g., alphabetical or by System.identityHashCode) or use tryLock with timeout.",
		Caveat:   "Heuristic intra-file lock pair ordering check based on variable identifiers.",
	},
	{
		ID:       "SK013-R11",
		Title:    "async void method outside UI event handler",
		Language: LangCSharp,
		Severity: SeverityError,
		What:     "A C# method is declared as async void without an (object sender, ...EventArgs e) event handler signature.",
		Why:      "Callers cannot await async void methods, exceptions crash the process directly on the SynchronizationContext/ThreadPool, and completion cannot be tracked.",
		Fix:      "Change the return type from async void to async Task.",
		Caveat:   "Heuristic signature check allowing standard EventArgs parameters.",
	},
	{
		ID:       "SK013-R12",
		Title:    "Synchronous blocking on Task (.Result, .Wait(), .GetAwaiter().GetResult())",
		Language: LangCSharp,
		Severity: SeverityError,
		What:     "Code blocks synchronously on a Task using .Result, .Wait(), or .GetAwaiter().GetResult().",
		Why:      "Sync-over-async causes classic SynchronizationContext deadlocks and thread-pool starvation under load.",
		Fix:      "Make the calling method async Task and use await instead of blocking synchronously.",
		Caveat:   "Heuristic call check; accessing Task.CompletedTask or already-awaited tasks in tests may still match if .Result is used directly.",
	},
	{
		ID:       "SK013-R13",
		Title:    "Unawaited or unobserved Task invocation",
		Language: LangCSharp,
		Severity: SeverityError,
		What:     "Task.Run, Task.Factory.StartNew, or an *Async(...) call is executed as a standalone statement without await, assignment, or return.",
		Why:      "Fire-and-forget tasks silently swallow exceptions, run out of order, and may be terminated abruptly on shutdown.",
		Fix:      "Await the task (await DoWorkAsync();) or store and observe the returned Task explicitly.",
		Caveat:   "Heuristic statement check for Task.Run / *Async calls not preceded by await, return, or assignment.",
	},
}

// Rules returns a copy of all supported concurrency review rules in deterministic order.
func Rules() []Rule {
	out := make([]Rule, len(allRules))
	copy(out, allRules)
	return out
}

// ParseLanguage validates and normalizes a language flag value.
func ParseLanguage(s string) (Language, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return LangAuto, nil
	case "go", "golang":
		return LangGo, nil
	case "jvm", "java", "kotlin", "kt":
		return LangJVM, nil
	case "csharp", "cs", "c#", "dotnet":
		return LangCSharp, nil
	default:
		return "", newError(ErrCodeInvalidUsage, fmt.Sprintf("unsupported language %q (want go|jvm|csharp|auto)", s))
	}
}

// ParseFormat validates and normalizes an output format flag value.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "md", "markdown":
		return FormatMarkdown, nil
	case "json":
		return FormatJSON, nil
	default:
		return "", newError(ErrCodeInvalidUsage, fmt.Sprintf("unsupported format %q (want json|md)", s))
	}
}

// Scan analyzes all matching source files under opts.Paths and returns a deterministic Report.
func Scan(opts ScanOptions) (Report, error) {
	if len(opts.Paths) == 0 {
		return Report{}, newError(ErrCodeInvalidUsage, "at least one path is required")
	}
	lang := opts.Language
	if lang == "" {
		lang = LangAuto
	}
	if _, err := ParseLanguage(string(lang)); err != nil {
		return Report{}, err
	}

	files, err := collectFiles(opts.Paths, lang)
	if err != nil {
		return Report{}, err
	}

	var findings []Finding
	for _, f := range files {
		found, err := scanFile(f.path, f.lang)
		if err != nil {
			return Report{}, err
		}
		findings = append(findings, found...)
	}

	sortFindings(findings)
	if findings == nil {
		findings = []Finding{}
	}

	summary := Summary{
		FilesScanned: len(files),
		Total:        len(findings),
	}
	for _, fn := range findings {
		if fn.Severity == SeverityError {
			summary.Errors++
		} else {
			summary.Warnings++
		}
	}
	return Report{Findings: findings, Summary: summary}, nil
}

// AnalyzeSource scans an in-memory source snippet with a virtual filename and returns deterministic findings.
func AnalyzeSource(filename string, content []byte, lang Language) ([]Finding, error) {
	if len(content) > MaxFileSizeBytes {
		return nil, newError(ErrCodeInputTooLarge, fmt.Sprintf("file %q exceeds max size of %d bytes", filename, MaxFileSizeBytes))
	}
	resolved := lang
	if resolved == "" || resolved == LangAuto {
		resolved = detectLangByExt(filename)
	}
	if resolved == "" {
		return []Finding{}, nil
	}
	findings := analyzeContent(filepath.ToSlash(filename), string(content), resolved, true)
	sortFindings(findings)
	if findings == nil {
		findings = []Finding{}
	}
	return findings, nil
}

// FormatReport renders a Report in JSON or Markdown format.
func FormatReport(rep Report, format Format) (string, error) {
	switch format {
	case FormatJSON:
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return "", newError(ErrCodeIO, err.Error())
		}
		return buf.String(), nil
	case FormatMarkdown:
		var sb strings.Builder
		sb.WriteString("# Concurrency Review Report\n\n")
		sb.WriteString(fmt.Sprintf("- **Files scanned**: %d\n", rep.Summary.FilesScanned))
		sb.WriteString(fmt.Sprintf("- **Total findings**: %d (errors: %d, warnings: %d)\n", rep.Summary.Total, rep.Summary.Errors, rep.Summary.Warnings))
		sb.WriteString("- **Note**: All findings are static heuristics, not formal proof of a bug. Verify context before refactoring.\n\n")
		if len(rep.Findings) == 0 {
			sb.WriteString("No concurrency findings detected.\n")
			return sb.String(), nil
		}
		sb.WriteString("## Findings\n\n")
		sb.WriteString("| Rule | Severity | Location | Message | Suggested Fix |\n")
		sb.WriteString("|---|---|---|---|---|\n")
		for _, f := range rep.Findings {
			sb.WriteString(fmt.Sprintf("| `%s` | %s (heuristic) | `%s:%d` | %s (`%s`) | %s |\n",
				f.RuleID, f.Severity, f.File, f.Line, escapeMD(f.Message), escapeMD(f.Snippet), escapeMD(f.Suggestion)))
		}
		return sb.String(), nil
	default:
		return "", newError(ErrCodeInvalidUsage, fmt.Sprintf("unsupported format %q", format))
	}
}

// FormatRules renders the catalog of rules in JSON or Markdown format.
func FormatRules(format Format) (string, error) {
	rules := Rules()
	switch format {
	case FormatJSON:
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rules); err != nil {
			return "", newError(ErrCodeIO, err.Error())
		}
		return buf.String(), nil
	case FormatMarkdown:
		var sb strings.Builder
		sb.WriteString("# Concurrency Review Rules\n\n")
		for _, r := range rules {
			sb.WriteString(fmt.Sprintf("## %s: %s\n\n", r.ID, r.Title))
			sb.WriteString(fmt.Sprintf("- **Language**: `%s`\n", r.Language))
			sb.WriteString(fmt.Sprintf("- **Severity**: `%s`\n", r.Severity))
			sb.WriteString(fmt.Sprintf("- **What**: %s\n", r.What))
			sb.WriteString(fmt.Sprintf("- **Why**: %s\n", r.Why))
			sb.WriteString(fmt.Sprintf("- **Fix**: %s\n", r.Fix))
			sb.WriteString(fmt.Sprintf("- **Heuristic caveat**: %s\n\n", r.Caveat))
		}
		return sb.String(), nil
	default:
		return "", newError(ErrCodeInvalidUsage, fmt.Sprintf("unsupported format %q", format))
	}
}

// RunCLI executes the command-line interface and returns the process exit code (0, 1, or 2).
func RunCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: concurrency-review <scan|rules> [options]")
		return 2
	}
	cmd := args[0]
	rest := args[1:]
	switch cmd {
	case "rules":
		fmtStr := "md"
		for i := 0; i < len(rest); i++ {
			a := rest[i]
			switch {
			case a == "--format" || a == "-f":
				if i+1 >= len(rest) {
					fmt.Fprintln(stderr, "error: --format requires a value (json|md)")
					return 2
				}
				i++
				fmtStr = rest[i]
			case strings.HasPrefix(a, "--format="):
				fmtStr = strings.TrimPrefix(a, "--format=")
			default:
				fmt.Fprintf(stderr, "error: unexpected argument %q for rules\n", a)
				return 2
			}
		}
		format, err := ParseFormat(fmtStr)
		if err != nil {
			fmt.Fprintln(stderr, err.Error())
			return 2
		}
		out, err := FormatRules(format)
		if err != nil {
			fmt.Fprintln(stderr, err.Error())
			return 2
		}
		fmt.Fprint(stdout, out)
		return 0

	case "scan":
		fmtStr := "md"
		langStr := "auto"
		var paths []string
		for i := 0; i < len(rest); i++ {
			a := rest[i]
			switch {
			case a == "--format" || a == "-f":
				if i+1 >= len(rest) {
					fmt.Fprintln(stderr, "error: --format requires a value (json|md)")
					return 2
				}
				i++
				fmtStr = rest[i]
			case strings.HasPrefix(a, "--format="):
				fmtStr = strings.TrimPrefix(a, "--format=")
			case a == "--lang" || a == "-l":
				if i+1 >= len(rest) {
					fmt.Fprintln(stderr, "error: --lang requires a value (go|jvm|csharp|auto)")
					return 2
				}
				i++
				langStr = rest[i]
			case strings.HasPrefix(a, "--lang="):
				langStr = strings.TrimPrefix(a, "--lang=")
			case strings.HasPrefix(a, "-"):
				fmt.Fprintf(stderr, "error: unknown flag %q\n", a)
				return 2
			default:
				paths = append(paths, a)
			}
		}
		format, err := ParseFormat(fmtStr)
		if err != nil {
			fmt.Fprintln(stderr, err.Error())
			return 2
		}
		lang, err := ParseLanguage(langStr)
		if err != nil {
			fmt.Fprintln(stderr, err.Error())
			return 2
		}
		rep, err := Scan(ScanOptions{Paths: paths, Language: lang})
		if err != nil {
			fmt.Fprintln(stderr, err.Error())
			return 2
		}
		out, err := FormatReport(rep, format)
		if err != nil {
			fmt.Fprintln(stderr, err.Error())
			return 2
		}
		fmt.Fprint(stdout, out)
		if rep.Summary.Errors > 0 {
			return 1
		}
		return 0

	default:
		fmt.Fprintf(stderr, "error: unknown command %q (expected scan or rules)\n", cmd)
		return 2
	}
}

type scannedFile struct {
	path string
	lang Language
}

func detectLangByExt(p string) Language {
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".go":
		return LangGo
	case ".java", ".kt":
		return LangJVM
	case ".cs":
		return LangCSharp
	default:
		return ""
	}
}

func matchesLangFilter(detected, filter Language) bool {
	if detected == "" {
		return false
	}
	if filter == LangAuto || filter == "" {
		return true
	}
	return detected == filter
}

func collectFiles(paths []string, filter Language) ([]scannedFile, error) {
	seen := make(map[string]bool)
	var out []scannedFile

	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, newError(ErrCodeIO, fmt.Sprintf("cannot access %q: %v", root, err))
		}
		if !info.IsDir() {
			detected := detectLangByExt(root)
			if matchesLangFilter(detected, filter) {
				slash := filepath.ToSlash(root)
				if !seen[slash] {
					seen[slash] = true
					out = append(out, scannedFile{path: root, lang: detected})
				}
			}
			continue
		}

		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				name := d.Name()
				if name == ".git" || name == "node_modules" || name == "vendor" || name == "bin" || name == "obj" {
					return filepath.SkipDir
				}
				return nil
			}
			detected := detectLangByExt(p)
			if !matchesLangFilter(detected, filter) {
				return nil
			}
			slash := filepath.ToSlash(p)
			if !seen[slash] {
				seen[slash] = true
				out = append(out, scannedFile{path: p, lang: detected})
				if len(out) > MaxFilesScanned {
					return ErrInputTooLarge
				}
			}
			return nil
		})
		if err != nil {
			if errors.Is(err, ErrInputTooLarge) {
				return nil, err
			}
			return nil, newError(ErrCodeIO, err.Error())
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return filepath.ToSlash(out[i].path) < filepath.ToSlash(out[j].path)
	})
	return out, nil
}

func scanFile(path string, lang Language) ([]Finding, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, newError(ErrCodeIO, err.Error())
	}
	if info.Size() > MaxFileSizeBytes {
		return nil, newError(ErrCodeInputTooLarge, fmt.Sprintf("file %q exceeds max size of %d bytes", path, MaxFileSizeBytes))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, newError(ErrCodeIO, err.Error())
	}
	goPre122 := true
	if lang == LangGo {
		goPre122 = isGoPre122(path)
	}
	return analyzeContent(filepath.ToSlash(path), string(data), lang, goPre122), nil
}

func isGoPre122(filePath string) bool {
	dir := filepath.Dir(filePath)
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(dir, "go.mod")
		data, err := os.ReadFile(candidate)
		if err == nil {
			return parseGoModPre122(string(data))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	// Check inline directive comment in the file itself if present, e.g., // go:version 1.21 or // go 1.22
	data, err := os.ReadFile(filePath)
	if err == nil {
		text := string(data)
		if strings.Contains(text, "go 1.22") || strings.Contains(text, "go 1.23") || strings.Contains(text, "go1.22") || strings.Contains(text, "go1.23") {
			return false
		}
	}
	return true
}

var reGoModVersion = regexp.MustCompile(`(?m)^\s*go\s+1\.(\d+)`)

func parseGoModPre122(modContent string) bool {
	m := reGoModVersion.FindStringSubmatch(modContent)
	if len(m) < 2 {
		return true
	}
	minor, err := strconv.Atoi(m[1])
	if err != nil {
		return true
	}
	return minor < 22
}

func sortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].RuleID < findings[j].RuleID
	})
}

func escapeMD(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")
	return strings.TrimSpace(s)
}

func trimSnippet(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 120 {
		return s[:120]
	}
	return s
}

func stripLineComment(line string) string {
	inStr := false
	var quote byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inStr {
			if c == '\\' {
				i++
				continue
			}
			if c == quote {
				inStr = false
			}
			continue
		}
		if c == '"' || c == '\'' || c == '`' {
			inStr = true
			quote = c
			continue
		}
		if c == '/' && i+1 < len(line) && line[i+1] == '/' {
			return line[:i]
		}
	}
	return line
}

func analyzeContent(file, content string, lang Language, goPre122 bool) []Finding {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	cleanLines := make([]string, len(lines))
	for i, l := range lines {
		cleanLines[i] = stripLineComment(l)
	}

	if strings.Contains(content, "// go 1.22") || strings.Contains(content, "// go 1.23") {
		goPre122 = false
	}
	if strings.Contains(content, "// go 1.21") || strings.Contains(content, "// go 1.20") {
		goPre122 = true
	}

	switch lang {
	case LangGo:
		return analyzeGo(file, lines, cleanLines, goPre122)
	case LangJVM:
		return analyzeJVM(file, lines, cleanLines)
	case LangCSharp:
		return analyzeCSharp(file, lines, cleanLines)
	default:
		return nil
	}
}

// Block extraction helper based on brace depth.
func extractBraceBlock(cleanLines []string, startLine int) (int, string) {
	depth := 0
	foundOpen := false
	var sb strings.Builder
	endLine := startLine
	for i := startLine; i < len(cleanLines); i++ {
		l := cleanLines[i]
		sb.WriteString(l)
		sb.WriteByte('\n')
		for j := 0; j < len(l); j++ {
			if l[j] == '{' {
				depth++
				foundOpen = true
			} else if l[j] == '}' {
				depth--
				if foundOpen && depth <= 0 {
					return i, sb.String()
				}
			}
		}
		endLine = i
	}
	return endLine, sb.String()
}

var (
	reGoFuncStart    = regexp.MustCompile(`\bgo\s+func\s*\(([^)]*)\)`)
	reForInfinite    = regexp.MustCompile(`\bfor\s*(\{|;|\s*$)`)
	reWgAdd          = regexp.MustCompile(`\b[A-Za-z0-9_]+\.Add\s*\(`)
	reMutexLock      = regexp.MustCompile(`\b([A-Za-z0-9_.]+)\.(RLock|Lock)\s*\(\s*\)`)
	reDeferUnlock    = regexp.MustCompile(`\bdefer\s+([A-Za-z0-9_.]+)\.(RUnlock|Unlock)\s*\(\s*\)`)
	reMutexValueCopy = regexp.MustCompile(`(\b\w+\s+sync\.(RWMutex|Mutex|WaitGroup)\b|:\=\s*\*?\w+\s*//\s*mutex|\bvar\s+\w+\s*=\s*\w*mu\b|\b\w+\s*:=\s*\w*mu\b)`)
	reForRangeLoop   = regexp.MustCompile(`\bfor\s+([A-Za-z_][A-Za-z0-9_]*)\s*(?:,\s*([A-Za-z_][A-Za-z0-9_]*))?\s*:=\s*(?:range\b|[^;]+;)`)
	reTimeAfter      = regexp.MustCompile(`\btime\.After\s*\(`)
	reMapMake        = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\s*(?::=|=)\s*make\s*\(\s*map\[|\b([A-Za-z_][A-Za-z0-9_]*)\s+map\[|\b([A-Za-z_][A-Za-z0-9_]*)\s*:?=\s*map\[[^\]]+\][^{]*\{`)
	reMapAssign      = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\s*\[[^\]]+\]\s*=`)
)

func analyzeGo(file string, rawLines, cleanLines []string, goPre122 bool) []Finding {
	var out []Finding

	// Track map variable names declared in the file.
	mapVars := make(map[string]bool)
	// Also common map names in concurrent code.
	mapVars["m"] = true
	mapVars["cache"] = true
	mapVars["scores"] = true
	mapVars["items"] = true
	mapVars["data"] = true
	for _, l := range cleanLines {
		if matches := reMapMake.FindAllStringSubmatch(l, -1); len(matches) > 0 {
			for _, m := range matches {
				for idx := 1; idx <= 3; idx++ {
					if m[idx] != "" {
						mapVars[m[idx]] = true
					}
				}
			}
		}
	}

	// Track struct types containing a sync.Mutex or sync.RWMutex.
	mutexStructs := make(map[string]bool)
	for i := 0; i < len(cleanLines); i++ {
		l := strings.TrimSpace(cleanLines[i])
		if strings.HasPrefix(l, "type ") && strings.Contains(l, "struct") {
			parts := strings.Fields(l)
			if len(parts) >= 3 {
				typeName := parts[1]
				_, blk := extractBraceBlock(cleanLines, i)
				if strings.Contains(blk, "sync.Mutex") || strings.Contains(blk, "sync.RWMutex") {
					mutexStructs[typeName] = true
				}
			}
		}
	}

	for i, cl := range cleanLines {
		lineNum := i + 1
		raw := trimSnippet(rawLines[i])

		// R01, R02, R07 inside go func(...) { ... }
		if m := reGoFuncStart.FindStringSubmatch(cl); len(m) > 0 {
			paramsStr := m[1]
			endIdx, block := extractBraceBlock(cleanLines, i)

			// R01: goroutine with infinite/unbounded loop and no ctx.Done() or channel exit
			if reForInfinite.MatchString(block) {
				hasExit := strings.Contains(block, ".Done()") ||
					strings.Contains(block, "<-done") ||
					strings.Contains(block, "<-stop") ||
					strings.Contains(block, "<-quit") ||
					strings.Contains(block, "return") ||
					strings.Contains(block, "break")
				if !hasExit {
					out = append(out, Finding{
						RuleID:     "SK013-R01",
						Severity:   SeverityError,
						Language:   LangGo,
						File:       file,
						Line:       lineNum,
						Snippet:    raw,
						Message:    "Goroutine contains an unbounded for-loop without ctx.Done(), stop channel, or return exit path",
						Suggestion: "Select on <-ctx.Done() or a stop channel inside the loop and return cleanly",
						Heuristic:  true,
					})
				}
			}

			// R02: wg.Add inside goroutine
			for j := i; j <= endIdx && j < len(cleanLines); j++ {
				if reWgAdd.MatchString(cleanLines[j]) {
					out = append(out, Finding{
						RuleID:     "SK013-R02",
						Severity:   SeverityError,
						Language:   LangGo,
						File:       file,
						Line:       j + 1,
						Snippet:    trimSnippet(rawLines[j]),
						Message:    "WaitGroup.Add called inside goroutine body races with WaitGroup.Wait",
						Suggestion: "Move wg.Add(1) before the go statement in the parent goroutine",
						Heuristic:  true,
					})
					break
				}
			}

			// R07: map write inside goroutine without Lock
			hasLockInGoroutine := strings.Contains(block, ".Lock()")
			if !hasLockInGoroutine {
				for j := i; j <= endIdx && j < len(cleanLines); j++ {
					if mm := reMapAssign.FindStringSubmatch(cleanLines[j]); len(mm) >= 2 {
						varName := mm[1]
						if mapVars[varName] {
							out = append(out, Finding{
								RuleID:     "SK013-R07",
								Severity:   SeverityError,
								Language:   LangGo,
								File:       file,
								Line:       j + 1,
								Snippet:    trimSnippet(rawLines[j]),
								Message:    fmt.Sprintf("Write to map %q inside goroutine without mutex lock", varName),
								Suggestion: "Guard concurrent map writes with a sync.Mutex / sync.RWMutex or use sync.Map",
								Heuristic:  true,
							})
							break
						}
					}
				}
			}
			_ = paramsStr
		}

		// R03: Lock() without defer Unlock()
		if m := reMutexLock.FindStringSubmatch(cl); len(m) >= 3 {
			if !strings.Contains(cl, "defer ") {
				muName := m[1]
				// Look ahead up to 15 lines in the current block for defer muName.Unlock() or RUnlock()
				hasDeferUnlock := false
				limit := i + 15
				if limit >= len(cleanLines) {
					limit = len(cleanLines) - 1
				}
				for j := i; j <= limit; j++ {
					if dm := reDeferUnlock.FindStringSubmatch(cleanLines[j]); len(dm) >= 2 {
						if dm[1] == muName {
							hasDeferUnlock = true
							break
						}
					}
				}
				if !hasDeferUnlock {
					out = append(out, Finding{
						RuleID:     "SK013-R03",
						Severity:   SeverityError,
						Language:   LangGo,
						File:       file,
						Line:       lineNum,
						Snippet:    raw,
						Message:    fmt.Sprintf("Mutex %q locked without a matching defer Unlock/RUnlock", muName),
						Suggestion: fmt.Sprintf("Add defer %s.Unlock() immediately after acquiring the lock", muName),
						Heuristic:  true,
					})
				}
			}
		}

		// R04: sync.Mutex copied by value (in function params, value receiver, or assignment)
		if isMutexCopiedByValue(cl, mutexStructs) {
			out = append(out, Finding{
				RuleID:     "SK013-R04",
				Severity:   SeverityError,
				Language:   LangGo,
				File:       file,
				Line:       lineNum,
				Snippet:    raw,
				Message:    "sync.Mutex or struct containing Mutex is copied by value",
				Suggestion: "Pass a pointer (*sync.Mutex) or use a pointer receiver on types embedding a Mutex",
				Heuristic:  true,
			})
		}

		// R05 & R06 inside for loops
		if strings.Contains(cl, "for ") || strings.HasPrefix(strings.TrimSpace(cl), "for{") {
			endLoop, loopBlock := extractBraceBlock(cleanLines, i)

			// R06: time.After in a loop
			for j := i + 1; j <= endLoop && j < len(cleanLines); j++ {
				if reTimeAfter.MatchString(cleanLines[j]) {
					out = append(out, Finding{
						RuleID:     "SK013-R06",
						Severity:   SeverityError,
						Language:   LangGo,
						File:       file,
						Line:       j + 1,
						Snippet:    trimSnippet(rawLines[j]),
						Message:    "time.After called inside a loop leaks underlying Timer instances until they fire",
						Suggestion: "Allocate time.NewTimer or time.NewTicker outside the loop and Reset/Stop it",
						Heuristic:  true,
					})
					break
				}
			}

			// R05: loop variable captured by goroutine with go.mod < 1.22
			if goPre122 {
				if fm := reForRangeLoop.FindStringSubmatch(cl); len(fm) >= 2 {
					var1 := fm[1]
					var2 := ""
					if len(fm) >= 3 {
						var2 = fm[2]
					}
					for j := i + 1; j <= endLoop && j < len(cleanLines); j++ {
						if gm := reGoFuncStart.FindStringSubmatch(cleanLines[j]); len(gm) >= 2 {
							goParams := strings.TrimSpace(gm[1])
							// If go func() takes no args and loop body doesn't shadow var1/var2 before line j
							if goParams == "" && !isShadowedBefore(cleanLines, i+1, j, var1, var2) {
								_, goBlk := extractBraceBlock(cleanLines, j)
								if usesIdentifier(goBlk, var1) || (var2 != "" && usesIdentifier(goBlk, var2)) {
									out = append(out, Finding{
										RuleID:     "SK013-R05",
										Severity:   SeverityError,
										Language:   LangGo,
										File:       file,
										Line:       j + 1,
										Snippet:    trimSnippet(rawLines[j]),
										Message:    "Loop iteration variable captured by goroutine closure with Go < 1.22",
										Suggestion: "Pass the loop variable as an argument to go func(v ...) or upgrade go.mod to >= 1.22",
										Heuristic:  true,
									})
									break
								}
							}
						}
					}
				}
			}
			_ = loopBlock
		}
	}
	return deduplicateFindings(out)
}

func isMutexCopiedByValue(cl string, mutexStructs map[string]bool) bool {
	t := strings.TrimSpace(cl)
	if strings.HasPrefix(t, "func") {
		// Check for non-pointer sync.Mutex / sync.RWMutex parameter or receiver
		if strings.Contains(t, "sync.Mutex") && !strings.Contains(t, "*sync.Mutex") {
			return true
		}
		if strings.Contains(t, "sync.RWMutex") && !strings.Contains(t, "*sync.RWMutex") {
			return true
		}
		for st := range mutexStructs {
			// Check value receiver: func (x StructName) or parameter (x StructName)
			reVal := regexp.MustCompile(`\(\s*[A-Za-z_][A-Za-z0-9_]*\s+` + regexp.QuoteMeta(st) + `\b`)
			if reVal.MatchString(t) {
				return true
			}
		}
	}
	if reMutexValueCopy.MatchString(t) && !strings.HasPrefix(t, "func") && !strings.Contains(t, "struct") {
		// Check if it's a struct field declaration (single identifier followed by sync.Mutex without = or :=)
		fields := strings.Fields(t)
		if len(fields) == 2 && (fields[1] == "sync.Mutex" || fields[1] == "sync.RWMutex" || fields[1] == "sync.WaitGroup") {
			return false
		}
		if strings.HasPrefix(t, "var ") && !strings.Contains(t, "=") {
			return false
		}
		return true
	}
	return false
}

func isShadowedBefore(cleanLines []string, start, end int, v1, v2 string) bool {
	for k := start; k < end && k < len(cleanLines); k++ {
		l := strings.TrimSpace(cleanLines[k])
		if v1 != "" && strings.Contains(l, ":=") && strings.HasSuffix(l, v1) {
			return true
		}
		if v2 != "" && strings.Contains(l, ":=") && strings.HasSuffix(l, v2) {
			return true
		}
	}
	return false
}

func usesIdentifier(block, ident string) bool {
	if ident == "" || ident == "_" {
		return false
	}
	// Strip the first line (the `go func() {` header) so we inspect the body.
	if idx := strings.IndexByte(block, '{'); idx >= 0 {
		block = block[idx+1:]
	}
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(ident) + `\b`)
	return re.MatchString(block)
}

var (
	reSynchronizedBlock  = regexp.MustCompile(`\bsynchronized\s*\(\s*([A-Za-z0-9_.]+)\s*\)`)
	reSynchronizedMethod = regexp.MustCompile(`\bsynchronized\b[^{;]+\{`)
	reBlockingIOInSync   = regexp.MustCompile(`(\bhttp\.send\b|\bhttpClient\.send\b|\bThread\.sleep\b|\bInputStream\b|\.read\s*\(|\.readLine\s*\(|\.executeQuery\s*\(|\.executeUpdate\s*\(|\.openStream\s*\(|\bSocket\s*\()`)
	reExecutorsNew       = regexp.MustCompile(`\bExecutors\.new[A-Za-z0-9_]+\s*\(`)
	reLockMethodCall     = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\.lock\s*\(\s*\)`)
)

func analyzeJVM(file string, rawLines, cleanLines []string) []Finding {
	var out []Finding
	fullClean := strings.Join(cleanLines, "\n")

	// Track lock order pairs: pair[0] locked before pair[1]
	type lockPair struct {
		first  string
		second string
		line   int
	}
	var observedPairs []lockPair

	for i, cl := range cleanLines {
		lineNum := i + 1
		raw := trimSnippet(rawLines[i])

		// R08: synchronized with blocking I/O (virtual thread pinning)
		if reSynchronizedBlock.MatchString(cl) || reSynchronizedMethod.MatchString(cl) {
			endIdx, block := extractBraceBlock(cleanLines, i)
			if reBlockingIOInSync.MatchString(block) {
				out = append(out, Finding{
					RuleID:     "SK013-R08",
					Severity:   SeverityError,
					Language:   LangJVM,
					File:       file,
					Line:       lineNum,
					Snippet:    raw,
					Message:    "Blocking I/O or sleep inside synchronized block/method pins Java virtual threads",
					Suggestion: "Replace synchronized with ReentrantLock around blocking I/O calls",
					Heuristic:  true,
				})
			}

			// Check nested synchronized(a) { synchronized(b) } for R10
			if m1 := reSynchronizedBlock.FindStringSubmatch(cl); len(m1) >= 2 {
				lock1 := m1[1]
				for j := i + 1; j <= endIdx && j < len(cleanLines); j++ {
					if m2 := reSynchronizedBlock.FindStringSubmatch(cleanLines[j]); len(m2) >= 2 {
						lock2 := m2[1]
						if lock1 != lock2 {
							observedPairs = append(observedPairs, lockPair{first: lock1, second: lock2, line: j + 1})
						}
					}
				}
			}
		}

		// Also check consecutive explicit lockA.lock(); lockB.lock() for R10
		if m1 := reLockMethodCall.FindStringSubmatch(cl); len(m1) >= 2 {
			lock1 := m1[1]
			for j := i + 1; j <= i+5 && j < len(cleanLines); j++ {
				if strings.Contains(cleanLines[j], ".unlock(") {
					break
				}
				if m2 := reLockMethodCall.FindStringSubmatch(cleanLines[j]); len(m2) >= 2 {
					lock2 := m2[1]
					if lock1 != lock2 {
						observedPairs = append(observedPairs, lockPair{first: lock1, second: lock2, line: j + 1})
					}
				}
			}
		}

		// R09: ExecutorService created without shutdown or try-with-resources
		if reExecutorsNew.MatchString(cl) {
			isTryWithResources := strings.Contains(cl, "try (") || strings.Contains(cl, "try(") ||
				(i > 0 && (strings.Contains(cleanLines[i-1], "try (") || strings.Contains(cleanLines[i-1], "try("))) ||
				strings.Contains(cl, ".use {")
			hasShutdown := strings.Contains(fullClean, ".shutdown(") ||
				strings.Contains(fullClean, ".shutdownNow(") ||
				strings.Contains(fullClean, ".close(")
			if !isTryWithResources && !hasShutdown {
				out = append(out, Finding{
					RuleID:     "SK013-R09",
					Severity:   SeverityError,
					Language:   LangJVM,
					File:       file,
					Line:       lineNum,
					Snippet:    raw,
					Message:    "ExecutorService created without shutdown(), shutdownNow(), or try-with-resources",
					Suggestion: "Wrap ExecutorService in try-with-resources or call shutdown() in a finally block",
					Heuristic:  true,
				})
			}
		}
	}

	// Evaluate R10 lock order inversions
	for idxA := 0; idxA < len(observedPairs); idxA++ {
		for idxB := idxA + 1; idxB < len(observedPairs); idxB++ {
			a := observedPairs[idxA]
			b := observedPairs[idxB]
			if a.first == b.second && a.second == b.first {
				out = append(out, Finding{
					RuleID:     "SK013-R10",
					Severity:   SeverityError,
					Language:   LangJVM,
					File:       file,
					Line:       b.line,
					Snippet:    trimSnippet(rawLines[b.line-1]),
					Message:    fmt.Sprintf("Inconsistent lock acquisition order: (%s -> %s) vs (%s -> %s)", a.first, a.second, b.first, b.second),
					Suggestion: "Acquire locks in a consistent global order across all methods to prevent deadlock",
					Heuristic:  true,
				})
			}
		}
	}

	return deduplicateFindings(out)
}

var (
	reAsyncVoid        = regexp.MustCompile(`\basync\s+void\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)`)
	reSyncBlockingTask = regexp.MustCompile(`(\.[Rr]esult\b|\.Wait\s*\(|\.GetAwaiter\s*\(\s*\)\.GetResult\s*\()`)
	reUnobservedTask   = regexp.MustCompile(`^\s*(?:Task\.Run|Task\.Factory\.StartNew|[A-Za-z0-9_.]+Async)\s*(?:<[^>]+>)?\s*\(`)
	reAssignment       = regexp.MustCompile(`(^|[^=!<>])=([^=>]|$)`)
)

func analyzeCSharp(file string, rawLines, cleanLines []string) []Finding {
	var out []Finding

	for i, cl := range cleanLines {
		lineNum := i + 1
		raw := trimSnippet(rawLines[i])

		// R11: async void outside event handlers
		if m := reAsyncVoid.FindStringSubmatch(cl); len(m) >= 3 {
			params := m[2]
			isEventHandler := strings.Contains(params, "EventArgs") ||
				(strings.Contains(params, "object") && strings.Contains(params, "sender"))
			if !isEventHandler {
				out = append(out, Finding{
					RuleID:     "SK013-R11",
					Severity:   SeverityError,
					Language:   LangCSharp,
					File:       file,
					Line:       lineNum,
					Snippet:    raw,
					Message:    fmt.Sprintf("Method %q is declared async void outside an event handler", m[1]),
					Suggestion: "Return async Task instead of async void so callers can await and catch exceptions",
					Heuristic:  true,
				})
			}
		}

		// R12: .Result, .Wait(), or .GetAwaiter().GetResult()
		if reSyncBlockingTask.MatchString(cl) {
			out = append(out, Finding{
				RuleID:     "SK013-R12",
				Severity:   SeverityError,
				Language:   LangCSharp,
				File:       file,
				Line:       lineNum,
				Snippet:    raw,
				Message:    "Synchronous blocking on Task via .Result, .Wait(), or .GetAwaiter().GetResult()",
				Suggestion: "Make the method async and use await instead of blocking synchronously",
				Heuristic:  true,
			})
		}

		// R13: Task without await or observation
		if reUnobservedTask.MatchString(cl) {
			trimmed := strings.TrimSpace(cl)
			if !strings.HasPrefix(trimmed, "await ") &&
				!strings.HasPrefix(trimmed, "return ") &&
				!reAssignment.MatchString(trimmed) {
				out = append(out, Finding{
					RuleID:     "SK013-R13",
					Severity:   SeverityError,
					Language:   LangCSharp,
					File:       file,
					Line:       lineNum,
					Snippet:    raw,
					Message:    "Task or *Async call invoked without await or variable assignment (fire-and-forget)",
					Suggestion: "Await the task or assign and observe its result/exceptions",
					Heuristic:  true,
				})
			}
		}
	}

	return deduplicateFindings(out)
}

func deduplicateFindings(in []Finding) []Finding {
	if len(in) <= 1 {
		return in
	}
	type key struct {
		rule string
		file string
		line int
	}
	seen := make(map[key]bool, len(in))
	var out []Finding
	for _, f := range in {
		k := key{rule: f.RuleID, file: f.File, line: f.Line}
		if !seen[k] {
			seen[k] = true
			out = append(out, f)
		}
	}
	return out
}
