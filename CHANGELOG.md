# Changelog

All notable changes to Unbake will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0]

### Added

- Initial `unbake` Go library (`Fix`, `Repair`, `Detect`, `DetectWithOptions`) for automatic mojibake detection and repair.
- Single-layer, multi-layer, and mixed-text mojibake repair across 10 single-byte legacy encodings (ISO-8859-1, Windows-1252 / sloppy-windows-1252, Windows-1250, Windows-1251, Windows-1253, Windows-1254, Windows-1257, ISO-8859-2, MacRoman, CP437) plus UTF-8 variants (CESU-8 and Modified UTF-8).
- Conservative (default) and permissive repair policies with explicit ambiguity and partial-recovery reporting.
- Allocation-free fast paths for clean ASCII and text with no detected mojibake signals; results depend on the input and options.
- Optional opt-in text transformations (BOM removal, line-ending normalization, control-character removal, terminal escape removal, HTML entity decoding, Unicode normalization) disabled by default.
- Configurable resource limits for untrusted input processing.
- Thin CLI under `cmd/unbake`.
- Comprehensive unit, integration, golden, multilingual, property-based, fuzz, and benchmark test suites.
