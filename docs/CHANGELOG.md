# Changelog

All notable changes to **encdec** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) as of 1.4.0.
Earlier releases used a `major.minor.patch` scheme with zero-padded fields (`1.32.00`,
`1.21.03`, ...), kept here verbatim for traceability.

Entries up to and including 1.21.03 were reconstructed from the RPM `%changelog` in
`__redhat/encdec.spec`; the current git repository only goes back to 2025-09-09.

## [2.1.0] — 2026-12-28

### Added
- String mode prompts for the string when none is given (`encdec enc`, `encdec dec`), so strings
  with shell-special characters (`!`, `;`, `$`, ...) need no quoting. The input is not echoed
  (`helperFunctions` `password` subpackage), unless `--debug` is passed. A string to encrypt
  must be typed twice, identically (up to three attempts); a string to decrypt is asked once.
  Prompts go to stderr, so `$(encdec ... -q)` captures the result only. When stdin is not a
  terminal, it is read instead, as with `-`.
- Tests for the prompt, its confirmation, the piped fallback, and the string-mode output.

### Changed
- String-mode results are now labelled `Encrypted string: ` / `Decrypted string: ` (were
  `Encoded string is: ` / `Decoded string is: `). With `-q`, the bare result is printed, as before.
- `golang.org/x/term` is now a direct dependency.

## [2.0.0] — 2026-12-22

### Changed — BREAKING
- AES-256-CFB support is removed: AES-256-GCM (Argon2id-derived key) is now the only scheme, for
  strings, files and directories. Data encrypted by 1.x **without** `-g` can no longer be
  decrypted; decrypt it with a 1.x binary before upgrading. Data encrypted with `-g` is unaffected.
- `-g` / `--gcm` is now an obsolete no-op: still accepted, so existing scripts do not break, but
  ignored and hidden from the help. It will be removed in a future major release.
- Build dependencies updated: `helperFunctions` v5 → v6.1.0 (encryption now comes from its
  `crypto` subpackage).

### Removed
- CFB-only tests (CFB default, CFB/GCM incompatibility); GCM tests merged into the regular suite.

### Added
- Every decryption error (string, file or directory mode) now says that data encrypted by 1.x
  without `-g` (AES-256-CFB) must be decrypted with encdec v1.8.0 or older, since GCM cannot tell
  that case apart from a wrong passphrase.
- Tests that `-g` / `--gcm` is still accepted and hidden, and that decryption errors carry the
  hint above.

## [1.8.0] — 2026-12-22

### Added
- String mode reads its input from stdin when the string argument is `-`, for both `encode` and
  `decode` (e.g. `jq -r .field file.json | encdec dec -gq -`). Trailing newlines are dropped
  before encoding; surrounding whitespace is dropped before decoding.
- Unit tests for stdin input.

## [1.7.0] — 2026-11-08

### Added
- `-g` / `--gcm`, to encrypt and decrypt with AES-256-GCM (key derived with Argon2id) instead of
  the default AES-256-CFB. It applies to string, file and directory modes. GCM is authenticated:
  a wrong passphrase or tampered data is now reported as an error instead of yielding garbage.
  The two formats are not interchangeable, and GCM is slower (one Argon2id key derivation per
  string or file). Without `-g`, behaviour is unchanged.
- Unit tests for GCM mode (strings, files, directories, wrong passphrase, tampering, and
  incompatibility with the default format).

### Changed
- Build dependencies updated (`helperFunctions` to v5.9.0, which provides the GCM functions).
- `version-bump.sh` bumps the version in `encdec.json` and in every packaging file in one go.
- Windows packaging is disabled for this release.
- `src/build.sh` and every packaging recipe now run `go vet` and `go test` before building, and
  inject the version and build date at link time. `build.sh` gained a `--dry-run` option.
- `encode`/`decode` help reworked: explicit synopses and examples for every mode.
- Package licence metadata corrected to GPL-3.0-or-later, matching `docs/LICENSE`.
- Build workflow aligned with the other tools: the RPM `make release` now records the `%changelog`
  entry on `develop` (pushed straight to `origin/develop`) instead of committing it on the built
  branch and pushing that branch, and refuses versions that would not make a valid git tag.
  The build-container provisioning scripts were refreshed as well (`__debian/install_build_deps.sh`
  is now `install-build-deps.sh`).

### Fixed
- `encdec version` reported a hardcoded `v1.6.0 (2026.09.03)`; it now shows the version and build
  date of the package it comes from (`dev (unknown)` for a plain `go build`).
- The Debian package build referenced the wrong Go module and undefined variables, and created
  `/opt/sbin` while installing to `/opt/bin`.
- The RPM no longer installs the binary setgid.


## [1.6.1] — 2026-10.13
### Changed
- Upgraded to GO v1.27.2
- Target repository names where updated to reflect the new Nexus repositories in all builder directories


## [1.6.0] — 2026-09-03

### Added
- `-d` / `--directory`, to recursively encode/decode every regular file below a root directory
  (defaulting to the current directory) using the same in-place semantics and flags as file mode.
  Mutually exclusive with `-f`/`--file`.
- `encdec version` subcommand, replacing the built-in `--version` flag.
- Windows packaging under `__windows/` (cross-compiled `.exe` bundled into a `.msi` with
  msitools' `wixl`).

### Changed
- Go version bump to 1.27.1.
- Build dependencies updated (`customError` to v3.1.0, `helperFunctions` to v5.4.0,
  `golang.org/x/crypto` to v0.56.0).

## [1.5.0] — 2026-08-12

### Changed
- Encryption and decryption are now delegated to the `helperFunctions` package instead of
  being implemented in-tree; `src/executor/helpers.go` was dropped in favor of the shared
  implementation.
- `-s` / `--secret` is now an *optional* passphrase of any length (defaulting to the empty
  passphrase). It is no longer a mandatory 32-byte key.
- Naming a destination file no longer overwrites the source file with it.
- `-k` / `--keep` now applies to in-place runs only, i.e. when no destination file is given.
- Packaging is driven by `Makefile`s in each of `__alpine/`, `__archlinux/`, `__debian/`
  and `__redhat/`; the numbered helper shell scripts were retired.

### Added
- `-F` / `--force`, to overwrite an existing destination file.
- Expanded unit tests for both file and string encrypt/decrypt paths.

### Removed
- `__redhat/PACKAGE_RPM.md`, superseded by the RedHat `Makefile`.

## [1.4.1] — 2026-07-13

### Changed
- Secret key management moved from the interactive `-p` flag to `-s`; `-p` was removed.
- README rewritten and expanded; `LICENSE` and `TODO.md` moved under `docs/`.

### Added
- Test files: `src/executor/filecrypt_test.go` and `src/executor/stringcrypt_test.go`.
- Project banner image (`images/encdec_banner.png`).

## [1.4.0] — 2026-07-12

### Changed
- Version numbering fully aligned with SemVer (`1.32.00` → `1.4.0`).
- Go version bump to 1.26.5.
- rpmbuild enhancements in `__redhat/Makefile`.

### Removed
- Last remnants of tito (`.tito/`), left over from the previous build system.

## [1.32.00] — 2026-05-12

### Changed
- Binary packaging structure overhauled for RHEL and Arch Linux; the spec file moved to
  `__redhat/encdec.spec` and a `Makefile` plus `updateChangelog.sh` were added.
- Go version bump to 1.26.3.

### Added
- Arch Linux packaging: `__archlinux/PKGBUILD` and its build-dependency scripts.

## [1.31.00] — 2026-04-14

### Fixed
- Decoding a string actually returned a re-encoded string instead of the decoded one.
- Version output, including the git commit hash.
- Unnecessary use of `Printf()`.

### Changed
- Error handling made consistent across the executor functions.
- Go version bump to 1.26.2, then downgraded to 1.26.1 because Alpine did not yet support
  1.26.2.
- Moved to `helperfunctions` v5; `src/executor/structs.go` renamed to `types.go`.

## [1.30.00-1] — 2025-11-17

### Changed
- Build dependencies updated; release number bumped accordingly.

## [1.30.00] — 2025-11-17

### Added
- A forgotten error path in the file encryption routine.

### Changed
- Proper error handling completed throughout.
- Go version bump to 1.25.4; major package and build-dependency update.
- `src/executor/crypto.go` renamed to `helpers.go`.

### Fixed
- Package name and other issues in the Alpine `APKBUILD` script.

### Removed
- The GitHub Actions release workflow, no longer needed.

## [1.21.03] — 2024-12-19

### Changed
- Go version bump to 1.23.4.

## [1.21.02] — 2024-08-13

### Changed
- Global variable re-scoping / variables reshuffling.

## [1.21.01] — 2024-08-12

### Changed
- Version bump, and tag fix in the GitHub Actions workflow.

## [1.21.00] — 2024-08-12

### Changed
- Inverted the quiet/verbose `-q` switch.

## [1.20.01] — 2024-08-11

### Fixed
- `-q` handling.
- Arch moniker on aarch64; the spec file was made more arch-independent.

## [1.20.00] — 2024-08-09

### Changed
- Better file handling for the destination file.
- Go version bump.

### Added
- GitHub Actions workflow.

## [1.10.00] — 2024-06-25

### Added
- `-q` switch.

### Changed
- Moved to the GitHub `helperFunctions` package.
- Updated to Go 1.22.4.

## [1.02.00] — 2023-11-06

### Fixed
- Argument count error.
- chown issue in packaging.

### Changed
- Version numbering scheme changed.
- Go version bump.

## [1.000] — 2023-08-02

### Changed
- First production-ready release.
- Changelog and forgotten release numbers in the packaging scripts updated.

## [0.200] — 2023-07-31

### Added
- File encryption/decryption capabilities.

### Changed
- Documentation and version updates; Go version bump.

## [0.100] — 2023-07-10

### Added
- Initial stub release.

[1.5.0]: https://github.com/jeanfrancoisgratton/encdec/releases/tag/v1.5.0
[1.4.1]: https://github.com/jeanfrancoisgratton/encdec/releases/tag/v1.4.1
[1.4.0]: https://github.com/jeanfrancoisgratton/encdec/releases/tag/v1.4.0
