package concurrencyreview_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	concurrencyreview "github.com/Trysac/sk013-concurrency-review"
)

func TestMinCasesVerbatim(t *testing.T) {
	cases := []struct {
		name     string
		filename string
		source   string
		wantRule string
	}{
		{
			name:     "case 1 R01",
			filename: "case1.go",
			source:   "package p\nfunc f() {\n\tgo func(){ for { work() } }()\n}\n",
			wantRule: "SK013-R01",
		},
		{
			name:     "case 2 R02",
			filename: "case2.go",
			source:   "package p\nfunc f() {\n\tgo func(){ wg.Add(1) }()\n}\n",
			wantRule: "SK013-R02",
		},
		{
			name:     "case 3 R03",
			filename: "case3.go",
			source:   "package p\nfunc f() {\n\tmu.Lock()\n\twork()\n}\n",
			wantRule: "SK013-R03",
		},
		{
			name:     "case 4 R08",
			filename: "Case4.java",
			source:   "class Case4 { void f() { synchronized(x){ http.send(); } } }\n",
			wantRule: "SK013-R08",
		},
		{
			name:     "case 5 R11",
			filename: "Case5.cs",
			source:   "class Case5 { async void Load() { } }\n",
			wantRule: "SK013-R11",
		},
		{
			name:     "case 6 R12",
			filename: "Case6.cs",
			source:   "class Case6 { void Run() { var v = task.Result; } }\n",
			wantRule: "SK013-R12",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings, err := concurrencyreview.AnalyzeSource(tc.filename, []byte(tc.source), concurrencyreview.LangAuto)
			if err != nil {
				t.Fatalf("AnalyzeSource(%q) unexpected error: %v", tc.filename, err)
			}
			found := false
			for _, f := range findings {
				if f.RuleID == tc.wantRule {
					found = true
					if !f.Heuristic {
						t.Fatalf("expected finding %s to have Heuristic=true", f.RuleID)
					}
				}
			}
			if !found {
				t.Fatalf("AnalyzeSource(%q) findings = %+v, expected rule %s", tc.filename, findings, tc.wantRule)
			}
		})
	}
}

func TestFixturesEveryRulePositiveAndNegative(t *testing.T) {
	ruleIDs := []struct {
		rule string
		pos  string
		neg  string
	}{
		{"SK013-R01", "testdata/fixtures/r01_pos.go", "testdata/fixtures/r01_neg.go"},
		{"SK013-R02", "testdata/fixtures/r02_pos.go", "testdata/fixtures/r02_neg.go"},
		{"SK013-R03", "testdata/fixtures/r03_pos.go", "testdata/fixtures/r03_neg.go"},
		{"SK013-R04", "testdata/fixtures/r04_pos.go", "testdata/fixtures/r04_neg.go"},
		{"SK013-R05", "testdata/fixtures/r05_pos.go", "testdata/fixtures/r05_neg.go"},
		{"SK013-R06", "testdata/fixtures/r06_pos.go", "testdata/fixtures/r06_neg.go"},
		{"SK013-R07", "testdata/fixtures/r07_pos.go", "testdata/fixtures/r07_neg.go"},
		{"SK013-R08", "testdata/fixtures/r08_pos.java", "testdata/fixtures/r08_neg.java"},
		{"SK013-R09", "testdata/fixtures/r09_pos.java", "testdata/fixtures/r09_neg.java"},
		{"SK013-R10", "testdata/fixtures/r10_pos.java", "testdata/fixtures/r10_neg.java"},
		{"SK013-R11", "testdata/fixtures/r11_pos.cs", "testdata/fixtures/r11_neg.cs"},
		{"SK013-R12", "testdata/fixtures/r12_pos.cs", "testdata/fixtures/r12_neg.cs"},
		{"SK013-R13", "testdata/fixtures/r13_pos.cs", "testdata/fixtures/r13_neg.cs"},
	}

	for _, tc := range ruleIDs {
		t.Run(tc.rule+"_positive", func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := concurrencyreview.RunCLI([]string{"scan", tc.pos, "--format", "json"}, &out, &errBuf)
			if code != 1 {
				t.Fatalf("RunCLI(scan %s) exit code = %d, want 1; stderr: %s", tc.pos, code, errBuf.String())
			}
			var rep concurrencyreview.Report
			if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
				t.Fatalf("invalid JSON output: %v", err)
			}
			found := false
			for _, f := range rep.Findings {
				if f.RuleID == tc.rule {
					found = true
				}
			}
			if !found {
				t.Fatalf("positive fixture %s did not trigger %s; got findings: %+v", tc.pos, tc.rule, rep.Findings)
			}
		})

		t.Run(tc.rule+"_negative", func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := concurrencyreview.RunCLI([]string{"scan", tc.neg, "--format", "json"}, &out, &errBuf)
			if code != 0 {
				t.Fatalf("RunCLI(scan %s) exit code = %d, want 0; output: %s; stderr: %s", tc.neg, code, out.String(), errBuf.String())
			}
		})
	}
}

func TestDeterministicOutputAcrossTwoRuns(t *testing.T) {
	for _, format := range []string{"json", "md"} {
		var out1, err1 bytes.Buffer
		code1 := concurrencyreview.RunCLI([]string{"scan", "testdata/fixtures", "--format", format}, &out1, &err1)
		if code1 != 1 {
			t.Fatalf("first run exit code = %d, want 1", code1)
		}

		var out2, err2 bytes.Buffer
		code2 := concurrencyreview.RunCLI([]string{"scan", "testdata/fixtures", "--format", format}, &out2, &err2)
		if code2 != 1 {
			t.Fatalf("second run exit code = %d, want 1", code2)
		}

		if !bytes.Equal(out1.Bytes(), out2.Bytes()) {
			t.Fatalf("output for format %s differed between runs", format)
		}
	}
}

func TestCLIUsageAndRules(t *testing.T) {
	// Exit code 2 when no arguments are given
	var out, errBuf bytes.Buffer
	if code := concurrencyreview.RunCLI(nil, &out, &errBuf); code != 2 {
		t.Fatalf("RunCLI(nil) = %d, want 2", code)
	}

	// Unknown command
	errBuf.Reset()
	if code := concurrencyreview.RunCLI([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("RunCLI(unknown) = %d, want 2", code)
	}

	// Rules in Markdown
	out.Reset()
	errBuf.Reset()
	if code := concurrencyreview.RunCLI([]string{"rules", "--format", "md"}, &out, &errBuf); code != 0 {
		t.Fatalf("RunCLI(rules --format md) = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "SK013-R01") || !strings.Contains(out.String(), "SK013-R13") {
		t.Fatalf("rules markdown missing expected rule IDs")
	}

	// Rules in JSON
	out.Reset()
	if code := concurrencyreview.RunCLI([]string{"rules", "--format=json"}, &out, &errBuf); code != 0 {
		t.Fatalf("RunCLI(rules --format=json) = %d, want 0", code)
	}
	var rules []concurrencyreview.Rule
	if err := json.Unmarshal(out.Bytes(), &rules); err != nil {
		t.Fatalf("unmarshal rules json: %v", err)
	}
	if len(rules) != 13 {
		t.Fatalf("len(rules) = %d, want 13", len(rules))
	}

	// Invalid format or flag on rules/scan
	badInvocations := [][]string{
		{"rules", "--format"},
		{"rules", "--format", "xml"},
		{"rules", "--extra"},
		{"scan"},
		{"scan", "testdata/fixtures", "--format"},
		{"scan", "testdata/fixtures", "--lang"},
		{"scan", "testdata/fixtures", "--lang", "rust"},
		{"scan", "testdata/fixtures", "--format", "yaml"},
		{"scan", "testdata/fixtures", "--unknown-flag"},
		{"scan", "testdata/does-not-exist"},
	}
	for _, args := range badInvocations {
		out.Reset()
		errBuf.Reset()
		if code := concurrencyreview.RunCLI(args, &out, &errBuf); code != 2 {
			t.Fatalf("RunCLI(%v) = %d, want 2", args, code)
		}
	}
}

func TestLanguageFilteringAndSizeLimit(t *testing.T) {
	// Filter only csharp on a Go positive fixture -> 0 findings
	rep, err := concurrencyreview.Scan(concurrencyreview.ScanOptions{
		Paths:    []string{"testdata/fixtures/r01_pos.go"},
		Language: concurrencyreview.LangCSharp,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Summary.Total != 0 {
		t.Fatalf("expected 0 findings when scanning Go file with --lang csharp, got %d", rep.Summary.Total)
	}

	// Oversized input check
	big := bytes.Repeat([]byte("a"), concurrencyreview.MaxFileSizeBytes+10)
	_, err = concurrencyreview.AnalyzeSource("huge.go", big, concurrencyreview.LangGo)
	if !errors.Is(err, concurrencyreview.ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}
}

func TestLiteAndProShellScripts(t *testing.T) {
	shPath, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("POSIX sh not found in PATH")
	}

	scripts := []string{
		filepath.FromSlash("skill/concurrency-review/scripts/scan.sh"),
		filepath.FromSlash("pro/concurrency-review/scripts/scan.sh"),
	}

	for _, script := range scripts {
		// Positive case: r02_pos.go should exit 1
		cmdPos := exec.Command(shPath, script, filepath.FromSlash("testdata/fixtures/r02_pos.go"))
		outPos, errPos := cmdPos.CombinedOutput()
		if errPos == nil {
			t.Fatalf("%s on r02_pos.go succeeded, want exit 1; output: %s", script, string(outPos))
		}
		if !strings.Contains(string(outPos), "SK013-R02") {
			t.Fatalf("%s output missing SK013-R02: %s", script, string(outPos))
		}

		// Negative case: r02_neg.go should exit 0
		cmdNeg := exec.Command(shPath, script, filepath.FromSlash("testdata/fixtures/r02_neg.go"))
		outNeg, errNeg := cmdNeg.CombinedOutput()
		if errNeg != nil {
			t.Fatalf("%s on r02_neg.go failed (%v), want exit 0; output: %s", script, errNeg, string(outNeg))
		}

		// Usage error: no args should exit 2
		cmdUsage := exec.Command(shPath, script)
		_, errUsage := cmdUsage.CombinedOutput()
		if errUsage == nil {
			t.Fatalf("%s with no args succeeded, want exit 2", script)
		}
	}
}

func ExampleAnalyzeSource() {
	src := []byte("package main\nfunc run() {\n\tgo func(){ wg.Add(1) }()\n}\n")
	findings, _ := concurrencyreview.AnalyzeSource("worker.go", src, concurrencyreview.LangGo)
	fmt.Println(findings[0].RuleID, findings[0].Heuristic)
	// Output:
	// SK013-R02 true
}

func TestAcceptanceLiteralsAndDocumentation(t *testing.T) {
	// Acceptance criterion: 'skill/concurrency-review/SKILL.md' frontmatter uses the ficha description verbatim
	skillPath := filepath.FromSlash("skill/concurrency-review/SKILL.md")
	skillContent, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("failed to read skill/concurrency-review/SKILL.md: %v", err)
	}
	expectedDesc := "Review concurrency in Go, Java/JVM and C# async: goroutine leaks, deadlocks, data races, async void, blocking calls and pinned virtual threads. Use when reviewing concurrent code or debugging hangs."
	if !strings.Contains(string(skillContent), expectedDesc) {
		t.Fatalf("skill/concurrency-review/SKILL.md missing exact description")
	}

	// Acceptance criterion: 'pro/concurrency-review/' holds SKILL.md, references, scripts, flows, examples, test-cases and 'templates/report.md'; 'pro/listing.md' exists
	reportTemplatePath := filepath.FromSlash("pro/concurrency-review/templates/report.md")
	if _, err := os.Stat(reportTemplatePath); err != nil {
		t.Fatalf("pro/concurrency-review/templates/report.md missing: %v", err)
	}

	proListingPath := filepath.FromSlash("pro/listing.md")
	listingContent, err := os.ReadFile(proListingPath)
	if err != nil {
		t.Fatalf("failed to read pro/listing.md: %v", err)
	}
	for _, heading := range []string{"Title", "Short description", "Long description", "Category", "Price", "Tags"} {
		if !strings.Contains(string(listingContent), heading) {
			t.Fatalf("pro/listing.md missing heading %q", heading)
		}
	}

	// Acceptance criterion: 'README.md' has '## Install', '## Usage' and '## Exit codes' in at most 70 lines
	readmePath := "README.md"
	readmeContent, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("failed to read README.md: %v", err)
	}
	readmeLines := strings.Split(string(readmeContent), "\n")
	if len(readmeLines) > 70 {
		t.Fatalf("README.md has %d lines, want <= 70", len(readmeLines))
	}
	for _, sec := range []string{"## Install", "## Usage", "## Exit codes"} {
		if !strings.Contains(string(readmeContent), sec) {
			t.Fatalf("README.md missing section %s", sec)
		}
	}

	// Acceptance criterion: 'docs/usage.md' and 'docs/rules.md' exist
	for _, docFile := range []string{"docs/usage.md", "docs/rules.md"} {
		if _, err := os.Stat(filepath.FromSlash(docFile)); err != nil {
			t.Fatalf("expected doc file %s to exist: %v", docFile, err)
		}
	}
}
