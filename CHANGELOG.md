# Changelog

> **This file is no longer updated after 1.4.2.** Release notes are now generated automatically from merged pull requests; see [GitHub Releases](https://github.com/dobrikov91/shubert/releases).

Notable changes up to 1.4.2 are documented below.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.4.2] - 2026-12-13
### Fixed
- Fader/knob (`OnChange`) commands no longer lag behind the control: while a command runs, only the newest value is kept and intermediate steps are dropped. Previously every MIDI step ran its command one after another, so a quick fader move replayed seconds of outdated values (e.g. volume via `curl`)

## [1.4.1] - 2026-09-05
### Added
- Automated GitHub release workflow: pushing a version tag builds native Linux/macOS/Windows binaries and publishes them as release assets
### Changed
- Docker CI now tags published images with the version number in addition to `:latest`

## [1.4.0] - 2026-09-05
### Changed
- Embed web UI templates and static assets into the binary, so the app can be distributed as a single self-contained file without the `templates` folder

## [1.3.0] - 2025-05-18
### Added
- Initial public release
- MIDI controller mapping to shell commands
- Web UI for configuration
- Docker (Linux) and native builds for Mac/Windows/Linux
- Basic test coverage for core logic 