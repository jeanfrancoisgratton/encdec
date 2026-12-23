// encdec
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// src/executor/types.go :
// Original file timestamp: 2024.08.11 07:42:43

package executor

/*	For now, we only declare the global variables we need in this tool
	Eventually, all functions will be wrapped around type structs and function receivers
*/

var Quiet = false

// Passphrase is not a key: helperFunctions derives the actual 32-byte AES-256
// key from it with Argon2id (and a random salt). Any length is therefore valid, and the empty
// passphrase -- the default, when -s is not given -- is a legitimate one.
var Passphrase = ""

// Keep only applies to in-place runs (no destination file given): it leaves the
// source alone instead of replacing it with the result.
var Keep = false

// Force allows an existing destination file to be overwritten.
var Force = false

// legacyFormatHint is appended to every decryption error: GCM cannot tell a wrong
// passphrase from data in the AES-256-CFB format that 2.0.0 dropped, so we point
// at the old binary in case it is the latter.
const legacyFormatHint = "if this data was encrypted with encdec v1.x without -g (AES-256-CFB, the default up to 1.8.0), " +
	"it can only be decrypted with encdec v1.8.0 or older"

var FileOps = false
var DirectoryOps = false
var DEBUG = false
