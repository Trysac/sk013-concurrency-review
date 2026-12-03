# Testing Strategy

## Test Tiers

1. **`TestMinCasesVerbatim`**: Validates exact snippets from the specification for rules R01, R02, R03, R08, R11, and R12.
2. **`TestFixturesEveryRule`**: Runs analysis against `testdata/fixtures/rXX_pos.*` and `testdata/fixtures/rXX_neg.*` for all 13 rules, verifying JSON structure and expected exit codes.
3. **`TestDeterministicOutput`**: Executes the scanner twice on identical inputs to ensure byte-for-byte output equality.
4. **`TestShellScripts`**: Executes the `skill/concurrency-review/scripts/scan.sh` and `pro/concurrency-review/scripts/scan.sh` against fixtures to verify portable POSIX compliance.
