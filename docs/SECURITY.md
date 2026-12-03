# Security Policy

## Threat Model

`concurrency-review` processes untrusted source files on local developer machines or CI environments. The tool does not execute code, nor does it perform network lookups or environment variable expansion.

### Defended

- **Resource Exhaustion**: Limits enforced at 10,000 files total and 2MiB per individual file. Files exceeding these limits return `ErrInputTooLarge`.
- **Unintended Execution**: The scanner treats inputs strictly as UTF-8 text. No build systems, compilers, or plugins are invoked during analysis.

### Not Defended

- The tool does not protect against malicious file names or path traversal outside of the provided scan directory; input sanitization is expected of the caller.
