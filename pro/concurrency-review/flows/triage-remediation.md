# Triage & Remediation Flow

Step-by-step workflow for the reviewing agent.

1. **Discovery**: Run static scan across target paths.
   ```sh
   concurrency-review scan src/ --format json > report.json
   ```

2. **Classification**:
   - Confirm each finding against call chains and lifetime requirements.
   - For Go concurrency, write reproducing tests executed under `go test -race`.

3. **Remediation**:
   - Apply minimal scoped fixes (e.g. `defer Unlock()`, `context.Context` cancellation).
   - Re-run scan to confirm resolution.
