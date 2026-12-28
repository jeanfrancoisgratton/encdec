// encdec
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/executor/input.go

package executor

import (
	"io"
	"os"
	"strings"

	ce "github.com/jeanfrancoisgratton/customError/v3"
	hfpw "github.com/jeanfrancoisgratton/helperFunctions/v6/password"
	"golang.org/x/term"
)

// StdinMarker is the string-mode argument that means "read the string from stdin"
const StdinMarker = "-"

// Stdin is where StringInput reads from when it does not prompt; tests swap it out.
var Stdin io.Reader = os.Stdin

// stdinIsTerminal and readHidden are variables so that tests can stand in for the terminal.
var stdinIsTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// confirmRetries is how many more times the user may try when the two entries of a
// confirmed prompt differ (so confirmRetries+1 attempts in all).
const confirmRetries = 2

// readHidden prompts for a string without echoing it (in clear with --debug). With confirm,
// the string must be typed twice, identically: a typo would otherwise go unnoticed, since
// nothing is echoed. helperFunctions prints its prompts, the newline after each input and
// its mismatch message on stdout: we send them to stderr instead, so that $(encdec enc -q)
// captures the result and nothing else, while the prompts still reach the user.
var readHidden = func(prompt string, confirm bool) (string, error) {
	stdout := os.Stdout
	os.Stdout = os.Stderr
	defer func() { os.Stdout = stdout }()
	if !confirm {
		return hfpw.GetPassword(prompt, DEBUG)
	}
	return hfpw.GetPasswordWithOptions(prompt, DEBUG, hfpw.GetPasswordOptions{
		Confirm:      true,
		Retries:      confirmRetries,
		ErrorMessage: "The two entries do not match",
	})
}

// StringInput returns the string to encode/decode, given the string-mode arguments:
//   - no argument: the user is prompted for it, without echo, which spares them from
//     quoting shell-special characters (!, ;, $, ...); a string to encode must be typed
//     twice. When stdin is not a terminal, it is read instead, as with "-"
//   - StdinMarker ("-"): the whole of Stdin
//   - anything else: the argument itself
//
// Input piped from echo, jq, etc. ends with a newline that is not part of the data:
// on encode, trailing CR/LF characters are dropped (as shell $(...) does); on decode,
// all surrounding whitespace is dropped, since it can never be part of a Base64 string.
// The latter also applies to a prompted string, the former is not needed there.
func StringInput(args []string, decoding bool) (string, *ce.CustomError) {
	switch {
	case len(args) == 0 && stdinIsTerminal():
		return promptString(decoding)
	case len(args) == 0, args[0] == StdinMarker:
		return readStdin(decoding)
	default:
		return args[0], nil
	}
}

func promptString(decoding bool) (string, *ce.CustomError) {
	prompt := "String to encrypt: "
	if decoding {
		prompt = "String to decrypt: "
	}
	// only what gets encrypted needs confirming: a mistyped ciphertext fails to decrypt anyway
	s, err := readHidden(prompt, !decoding)
	if err != nil {
		return "", &ce.CustomError{Title: "Unable to read the string", Message: err.Error()}
	}
	if decoding {
		s = strings.TrimSpace(s)
	}
	return s, nil
}

func readStdin(decoding bool) (string, *ce.CustomError) {
	data, err := io.ReadAll(Stdin)
	if err != nil {
		return "", &ce.CustomError{Title: "Unable to read stdin", Message: err.Error()}
	}
	if decoding {
		return strings.TrimSpace(string(data)), nil
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}
