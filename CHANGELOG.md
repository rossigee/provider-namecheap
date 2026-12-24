# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v0.7.9] - 2026-12-25

### Fixed
- Nil-check `ProviderConfigReference` before lookup in Domain, DNSRecord, and SSLCertificate controllers to avoid panics when the reference is unset.
- Retry helper no longer cancels the per-attempt context before the caller can read the HTTP response body.

### Changed
- Built with Go 1.27.5 (previously 1.27.4).
- Bumped Go module dependencies. `crossplane-runtime/v2` remains on the rossigee fork `v2.5.0-dev-5`.
- Install and example package pins now reference v0.7.9.

## [v0.7.7] - 2026-11-12

### Changed
- Built with Go 1.27.4 (previously 1.27.3).

## [v0.7.5] - 2026-09-24

### Changed
- Updated release metadata and installation references for v0.7.5.
- Standardized tag-only release publishing for both supported Linux architectures.
- Ensured cross-architecture image builds use target-specific binaries.
- Raised the Crossplane minimum version to v2.5.0.
