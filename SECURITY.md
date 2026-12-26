# Security Policy

## Security Model

CalcMark is designed to be safe for evaluating user-provided calculation code. The interpreter implements multiple layers of protection against denial-of-service (DOS) attacks and malicious inputs.

## Input Limits

### File Size Limits

**CLI Tool** (`cmd/calcmark`):
- Maximum file size: **1 MB**
- Rationale: Prevents memory exhaustion from huge files

**Library Usage**:
- No built-in limits - users should implement appropriate limits for their use case
- Recommendation: 100KB for interactive editors, 1MB for batch processing

### Expression Complexity Limits

**Nesting Depth** (planned):
- Maximum expression depth: **100 levels**
- Example: `(((((...))))` with 100 nested parentheses

**Token Count**:
- Maximum tokens on one line: **10,000 tokens**; the lines around it still calculate
- Prevents "token bomb" attacks

**Exponents**:
- The `^` operator accepts exponents from **-1000 to 1000**
- A power with more than **10,000 digits** before the decimal point is an error; digits after it are rounded there
- Prevents a few characters (`2 ^ 10000000`) from exhausting CPU and memory

**Growth Periods**:
- `compound` accepts **0 to 10,000** periods, and rounds as it multiplies

### String Length Limits

**Identifiers**:
- Maximum length: **256 characters**
- Prevents extremely long variable names

**Number Literals**:
- Maximum length: **100 characters**, not counting `_` separators
- Prevents pathological number parsing

## File Content Validation

All CLI entry points (eval, convert, edit) and the TUI editor validate file content before parsing:

1. **Magic Number Detection**: Rejects files matching known binary format signatures (PNG, JPEG, GIF, PDF, ZIP, GZIP, ELF, PE/MZ, WASM, RIFF, OGG, FLAC, BMP, TIFF, SQLite, 7Z, RAR, Java class, Mach-O)
2. **Null Byte Detection**: Scans the first 8 KB for null bytes (0x00), which never appear in valid text files
3. **UTF-8 Validation**: Rejects content that is not valid UTF-8 text

This prevents attacks where a binary file (e.g., `malware.gif`) is renamed to `exploit.cm` and opened by the interpreter.

## Denial of Service Protections

### Protection Mechanisms

1. **File Size Validation**: Reject files >1MB before processing
2. **File Content Validation**: Reject binary/non-text content before parsing
3. **Path Validation**: Block directory traversal (`..` in paths) for **input** files
4. **Extension Validation**: Only `.cm` and `.calcmark` files for input
5. **Timeout Protection** (recommended): Set timeouts in production environments

Note: Output commands (`:output`, `:save`) allow writing to any path the user specifies, including paths with `..`. This is intentional - users should be able to export results anywhere they have write access.

### Recommended Timeouts

```go
// Example: Evaluation with timeout
ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
defer cancel()

doneChan := make(chan result)
go func() {
    res, err := calcmark.Eval(userInput)
    doneChan <- result{res, err}
}()

select {
case r := <-doneChan:
    // Process result
case <-ctx.Done():
    // Handle timeout
}
```

### Attack Vectors and Mitigations

| Attack | Mitigation |
|--------|------------|
| Huge file (e.g., 1GB) | File size limit (1MB for CLI) |
| Binary file renamed to .cm | Magic number + null byte + UTF-8 validation |
| Deep nesting `(((...)))` | Depth tracking (planned: 100 levels) |
| Token bomb `x1+x2+x3+...` | Token count limit (planned: 10K) |
| Infinite loop in calculation | No loops in language (by design) |
| Regex DOS | No regex in language (by design) |
| Runaway power `2 ^ 10000000` | Exponent ceiling (1000) and result size limit (10,000 digits) |
| Memory exhaustion | Limits on all inputs |

## Language Server Protocol (`cm lsp`)

The LSP server inherits all protections from the evaluation pipeline and adds:

- **Per-evaluation timeout**: Each evaluation is wrapped in `context.WithTimeout` (1 second), checked before every block and statement, so an evaluation that runs over stops with a `timeout` diagnostic. Malicious documents cannot hang the server.
- **Document size limit**: Documents larger than 1MB are rejected on `textDocument/didOpen` and `textDocument/didChange` with a diagnostic.
- **Panic recovery**: The evaluation entry point is wrapped in `recover()`. The server logs the panic, publishes a diagnostic, and continues serving. It never crashes on malformed input.
- **HTML sanitization**: Rendered HTML passes through bluemonday before being sent to editor webviews, preventing XSS even if gomarkdown has a bypass.
- **Full document sync**: The server uses full document sync mode (`TextDocumentSyncKind=1`), eliminating sync drift between client and server state.
- **Loopback-only binding**: The future `cm watch` HTTP server will bind to `127.0.0.1` only, never `0.0.0.0`. A random session token in the URL prevents cross-origin access.

## Model Context Protocol (`cm mcp`)

`cm mcp` speaks to the AI agent that started it, over stdin and stdout. Its tools take the document's text and return data. They never open a file, run a command or use the network, so an agent gains no access it did not have. One call is limited to 1 MB of text and 10 seconds, and a failure inside one call is returned as an error without ending the session.

## Security Best Practices

### For Library Users

1. **Validate Input Size**: Check input length before parsing
   ```go
   const maxInputSize = 100 * 1024 // 100KB
   if len(userInput) > maxInputSize {
       return errors.New("input too large")
   }
   ```

2. **Set Timeouts**: Pass a `context.WithTimeout` context to `Evaluator.EvaluateContext` (or `Interpreter.EvalContext`)
3. **Isolate Evaluations**: Use separate environments per user/session
4. **Sanitize File Paths**: Validate paths before file operations
5. **Rate Limit**: Implement rate limiting for public APIs

### For Application Developers

1. **Run in Sandbox**: Consider running CalcMark in isolated environments
2. **Resource Limits**: Use cgroups or containers to limit CPU/memory
3. **Monitor Usage**: Track evaluation times and resource usage
4. **Log Errors**: Log validation failures for security monitoring

## Reporting Security Issues

If you discover a security vulnerability in CalcMark:

1. **Do NOT** open a public GitHub issue
2. Email: [security contact - TBD]
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

We will respond within 48 hours and provide updates as we investigate.

## Security Roadmap

Planned security enhancements:

- [ ] Implement nesting depth limits (v0.2.0)
- [ ] Implement token count limits (v0.2.0)
- [ ] Add security benchmarks (v0.2.0)
- [ ] Fuzzing infrastructure (v0.3.0)
- [ ] Security audit (v1.0.0)

## Known Limitations

### Not Sandboxed

CalcMark runs in the same process as your application. It does NOT provide:
- OS-level sandboxing
- Network isolation
- File system isolation

For high-security environments, run CalcMark in a container or VM.

### No Code Execution Prevention

CalcMark evaluates mathematical expressions. While it doesn't support:
- System calls
- File I/O
- Network access
- Code injection

...it can still consume CPU and memory. Apply appropriate limits.

## Compliance

### Data Privacy

CalcMark does NOT:
- Store user data
- Make network requests
- Access the file system (except when explicitly loading .cm files)
- Log sensitive information

### Recovery Copies

While a document in the editor has unsaved text, a copy is kept in `$XDG_STATE_HOME/calcmark/recovery` (default `~/.local/state/calcmark/recovery`). Only the user can read it (directory `0700`, files `0600`), it never leaves the computer, and it is removed on save or quit.

### Third-Party Dependencies

CalcMark has minimal dependencies:
- `github.com/shopspring/decimal` - Arbitrary precision math
- Go standard library

All dependencies are audited for security issues.

## Version Support

- **Current version**: Security updates provided
- **Previous minor version**: Critical fixes only
- **Older versions**: No security support

Upgrade to the latest version for best security.

## References

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [Go Security Best Practices](https://golang.org/doc/security)
- [CWE: Common Weakness Enumeration](https://cwe.mitre.org/)
