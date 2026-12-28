<img src="./images/encdec_banner.png" alt="encdec logo" height="768" width="1024" />

# encdec
___
A small command-line tool to **encrypt/decrypt strings and files** using authenticated
AES-256-GCM.

> A note on terminology: throughout this project the words *encode/encrypt* and *decode/decrypt*
> are used loosely and interchangeably. They are technically different things — this is a
> deliberate, non-pedantic shortcut, not a mistake.

---

## Overview

`encdec` operates in three modes:

- **String mode** (default): encrypts/decrypts a string passed as an argument, read from
  stdin when the argument is `-`, or prompted for (without echo) when there is no argument,
  printing the result to stdout.
- **File mode** (`-f`): encrypts/decrypts a file on disk. The file is read in full, so memory
  usage is proportional to its size.
- **Directory mode** (`-d`): recursively encrypts/decrypts every regular file below a root
  directory, using the same in-place semantics as file mode on each one.

The cryptography itself is not implemented here: all modes delegate to
[helperFunctions](https://github.com/jeanfrancoisgratton/helperFunctions) (`v6`, `crypto`
subpackage), which uses **AES-256-GCM**: the key is derived from the passphrase with Argon2id and
a random salt; salt and nonce are prepended to the ciphertext, which carries a GCM
authentication tag. See [Encryption scheme](#encryption-scheme-aes-256-gcm).

The result is emitted as standard Base64. Encrypted files are therefore Base64
*text*, not raw binary, and are written with `0600` permissions.

>**IMPORTANT NOTE — breaking change in 2.0.0:**<br>
>AES-256-CFB, the default scheme up to 1.8.x, is gone: encdec 2.0.0 and later only use AES-256-GCM.
>Data encrypted by 1.x **without** `-g` **cannot** be decrypted by 2.0.0: decrypt it with a 1.x
>binary (and re-encrypt it with 2.0.0) before upgrading. Data encrypted by 1.x **with** `-g`
>decrypts as before. `-g, --gcm` is still accepted, so existing scripts keep working, but it is
>ignored and no longer listed in the help.

## Usage

```
encdec {encode|decode} [flags] [string | - | file] [destfile]
```

Subcommands (with aliases):

| Command             | Alias | Description                          |
|---------------------|-------|--------------------------------------|
| `encode`            | `enc` | Encrypt a string, file, or directory |
| `decode`            | `dec` | Decrypt a string, file, or directory |
| `version`           |       | Show the software version            |

Flags:

| Flag              | Scope           | Description                                                        |
|-------------------|-----------------|-------------------------------------------------------------------|
| `-s, --secret`    | global          | Encryption/decryption passphrase; optional, of any length          |
| `-q, --quiet`     | global          | Print only the resulting string, no decoration                    |
| `--debug`         | global          | Show extra debug output                                           |
| `-f, --file`      | encode/decode   | Operate on a file instead of a string                             |
| `-d, --directory` | encode/decode   | Operate on a directory instead of a string (mutually exclusive with `-f`) |
| `-k, --keep`      | encode/decode   | Keep the original file instead of replacing it in place (in-place runs only) |
| `-F, --force`     | encode/decode   | Overwrite the destination file if it already exists               |

### String mode

```sh
encdec encode "some secret text"
encdec decode AAECAwQF...     # the Base64 blob produced above
```

The result is written to stdout, labelled `Encrypted string: ` / `Decrypted string: `. Use `-q`
to print just the raw value (handy for piping into other commands, or for `$(...)`).

**Prompted input.** Leave the string out and encdec prompts for it, with `String to encrypt: ` /
`String to decrypt: `. This saves you from quoting strings full of characters the shell
interprets (`!`, `;`, `$`, backquotes, ...):

```sh
$ encdec encode -s PASSPHRASE
String to encrypt:                      # type My!Passw0rd; -- nothing is echoed
Confirm (retype the same input):        # ... and once more
Encrypted string: AAECAwQF...
$ secret=$(encdec decode -q -s PASSPHRASE)
String to decrypt:
```

What you type is not echoed, unless `--debug` is passed. Since you can't see it, a string to
**encrypt** must be typed twice: if the two entries differ, you are told so and asked again,
up to three attempts in all, after which encdec gives up with an error. A string to decrypt is
asked only once: a mistyped ciphertext simply fails to decrypt. The prompts are written to stderr, so
`$(encdec ... -q)` captures the result only. When decoding, surrounding whitespace in what you
type is dropped. If stdin is not a terminal (a pipe, a file), there is nobody to prompt: encdec
reads stdin instead, exactly as with `-` below.

(Without the prompt, single quotes do the job in most shells: `encdec encode 'My!Passw0rd;'`.)

Pass `-` instead of the string to read it from **stdin**, so encdec can sit in a pipeline:

```sh
echo "some secret text" | encdec encode -q -
jq -r '.someField' someFile.json | encdec decode -q -
vault kv get -field=password secret/app | encdec decode -q -s PASSPHRASE -
```

stdin is read until EOF and taken as a single string. Trailing newlines (`\n`, `\r\n`) are
dropped before encoding, as the shell does with `$(...)`, so `echo` and `printf` give the same
result. When decoding, all surrounding whitespace is dropped (it can never be part of Base64).
Note that `jq` needs `-r`, otherwise it prints the value with its JSON quotes.
Because `-` means stdin, the one-character string `-` itself can only be encoded via stdin
(`echo - | encdec encode -`).

### File mode (requires `-f`)

```sh
encdec encode -f secrets.txt              # encrypts secrets.txt in place
encdec encode -f -k secrets.txt           # keeps secrets.txt, writes secrets.txt.enc
encdec encode -f secrets.txt out.enc      # writes ciphertext to out.enc, secrets.txt untouched
encdec encode -f -F secrets.txt out.enc   # ... overwriting out.enc if it already exists
encdec decode -f secrets.txt              # decrypts secrets.txt in place
```

Behaviour with respect to the destination file:

- If **no destination** is given, encdec works **in place**: it writes to a scratch file
  (`<source>.enc` / `<source>.dec`) and then, unless `-k` is passed, removes the original and
  renames the result back to the original name. With `-k`, the original is left alone and the
  result stays under its `.enc`/`.dec` name.
- If a **destination** is given, the result is written there and the **source is left
  untouched**. `-k` has no effect in this mode — there is no in-place replacement to opt out of.
- An existing destination is **never overwritten** unless `-F, --force` is passed. This covers
  the scratch file of an in-place run too, so a leftover `foo.enc` from an aborted run will not
  be silently destroyed.

### Directory mode (requires `-d`)

```sh
encdec encode -d                 # encrypts every regular file under the current directory
encdec encode -d /path/to/dir    # encrypts every regular file under /path/to/dir
encdec decode -d -k /path/to/dir # decrypts in place, keeping each source file's .dec copy
```

`-d` walks the given root directory recursively (the current directory if none is given) and
applies the same in-place logic as file mode to every regular file it finds; symlinks and other
special files are left untouched. `-d` and `-f` are mutually exclusive. `-k` and `-F` behave
exactly as they do in file mode, applied per file.

### Encryption scheme: AES-256-GCM

Every mode encrypts with AES-256-GCM, which gives:

- **Authentication**: decrypting with the wrong passphrase, or decrypting data that was
  tampered with or corrupted, fails with an error instead of returning garbage.
- **A hardened key derivation**: the key comes from Argon2id, a deliberately slow and
  memory-hard function, with a fresh random salt on every encryption, so guessing the
  passphrase by brute force is expensive.

The price is speed: every encryption and every decryption runs Argon2id, which takes 64 MiB of
memory and a noticeable amount of CPU time (tens of milliseconds on a modern machine). That cost
does not matter for a single string or file, but it is paid *once per file* in directory mode, so
`-d` over a tree with thousands of files takes a while.

`-g, --gcm`, which selected GCM in 1.x, is now an ignored, hidden flag kept only so that existing
scripts do not break; it will be removed in a future major release.

### The passphrase

`-s` takes a **passphrase**, not a raw key: the 32-byte AES-256 key is derived from it with
Argon2id, so any length works.

```sh
encdec encode -s "correct horse battery staple" "top secret"
```

The passphrase is **optional**. Omitting `-s` (or passing `-s ""`) uses the empty passphrase, which
is a perfectly valid one — the data still gets encrypted, but with a key anyone can reproduce. Use
it for scrambling, not for secrecy.

There is no recovery mechanism: if you lose the passphrase you used to encrypt something, the data
is unrecoverable, so store it safely. Decrypting with the wrong passphrase is reported as an error.

> **Format change in 1.5.0:** the on-disk/on-wire format changed when encryption moved to
> `helperFunctions`. Data encrypted by 1.4.1 or earlier **cannot** be decrypted by 1.5.0 and later.
> Decrypt anything you still care about with the old binary before upgrading.
>
> **Format change in 2.0.0:** AES-256-CFB was dropped. Data encrypted by 1.5.0–1.8.x without `-g`
> **cannot** be decrypted by 2.0.0 and later; data encrypted with `-g` still can.

## Build & Install

You can build from source or grab a pre-built package.

### From source

Requirements: a Go toolchain (see `src/go.mod` for the version) and Git.

```sh
git clone https://github.com/jeanfrancoisgratton/encdec.git
cd encdec/src

./updateBuildDeps.sh   # optional: refresh module dependencies
./build.sh             # builds and installs the binary
```

By default `build.sh` runs `go vet` and `go test`, then compiles a stripped, trimmed static binary
(`CGO_ENABLED=0`, `-ldflags="-s -w"`) into `/opt/bin`, with the version from `encdec.json` and the
build date injected at link time (`encdec version` shows them; a plain `go build` reports
`dev (unknown)`). You can override the destination:

```sh
./build.sh /usr/local/bin      # install elsewhere
./build.sh -b mytool /opt/bin  # override the binary name
./build.sh --dry-run           # vet, test and build, then delete the binary
```

### Binary packages

Packaging scripts and specs are provided for several distributions:

- **Alpine** — `__alpine/` (APKBUILD)
- **Arch Linux** — `__archlinux/` (PKGBUILD)
- **Debian** — `__debian/`
- **RedHat / RPM** — `__redhat/`
- **Windows** — `__windows/` (cross-compiled `.exe` packaged into a `.msi`)

These build recipes depend on the author's own build containers and are not guaranteed to work
out of the box elsewhere. As an easier alternative, pre-built packages are published at:

<https://github.com/jeanfrancoisgratton/encdec/releases>

## License

Released under the **GNU General Public License v3** — see [docs/LICENSE](docs/LICENSE).

## Author

Jean-François Gratton — <jean-francois@famillegratton.net>
