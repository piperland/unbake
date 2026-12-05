# Security Policy

## Scope and Security Boundaries

Unbake detects and repairs character-encoding corruption (mojibake) in Unicode text.

Unbake is **not**:

- An HTML sanitizer or XSS defense.
- An SQL injection defense.
- A malware scanner or content moderation system.
- A Unicode confusable-character or homoglyph security solution.
- An authentication or authorization mechanism.

Encoding repair can produce characters that did not appear in the corrupted input, including markup-significant characters (`<`, `>`, `"`, `'`, `&`). Applications must apply context-appropriate validation, escaping, or sanitization downstream after repair.

## Handling Untrusted Input

- All repair operations enforce configurable bounds on input size (`MaxInputBytes`), output size (`MaxOutputBytes`), repair passes (`MaxPasses`), candidate evaluation, and total work (`MaxWorkUnits`).
- Diagnostics are disabled by default and never copy raw input snippets unless `IncludeSnippets` is explicitly enabled.
- Unbake collects no telemetry, makes no network requests, and never logs application data.

## Reporting a Vulnerability

Please report suspected security vulnerabilities privately to the repository maintainers via GitHub Security Advisories on `piperland/unbake`. Do not open public issues for undisclosed security vulnerabilities.

Include:

- A minimal reproduction input or test case.
- The `unbake` version and Go toolchain version.
- The observed failure mode (panic, unbounded memory/CPU growth, invalid UTF-8 output, etc.).
