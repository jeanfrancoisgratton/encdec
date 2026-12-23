// encdec
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/executor/stdin.go

package executor

import (
	"io"
	"os"
	"strings"

	ce "github.com/jeanfrancoisgratton/customError/v3"
)

// StdinMarker is the string-mode argument that means "read the string from stdin"
const StdinMarker = "-"

// Stdin is where ReadStringArg reads from when given StdinMarker; tests swap it out.
var Stdin io.Reader = os.Stdin

// ReadStringArg returns the string to encode/decode: arg itself, or, when arg is
// StdinMarker, the whole of Stdin.
// Input piped from echo, jq, etc. ends with a newline that is not part of the data:
// on encode, trailing CR/LF characters are dropped (as shell $(...) does); on decode,
// all surrounding whitespace is dropped, since it can never be part of a Base64 string.
func ReadStringArg(arg string, decoding bool) (string, *ce.CustomError) {
	if arg != StdinMarker {
		return arg, nil
	}
	data, err := io.ReadAll(Stdin)
	if err != nil {
		return "", &ce.CustomError{Title: "Unable to read stdin", Message: err.Error()}
	}
	if decoding {
		return strings.TrimSpace(string(data)), nil
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}
