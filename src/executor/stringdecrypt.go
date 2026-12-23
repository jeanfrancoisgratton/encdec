// encdec
// Écrit par J.F. Gratton <jean-francois@famillegratton.net>
// Orininal name: src/executor/stringdecrypt.go

package executor

import (
	"fmt"

	ce "github.com/jeanfrancoisgratton/customError/v3"
	hfcr "github.com/jeanfrancoisgratton/helperFunctions/v6/crypto"
)

// Decode deciphers a string produced by Encode(). GCM is authenticated, so a
// wrong passphrase, tampered or malformed data is reported as an error; any
// panic from below is caught and turned into a CustomError as well.
func Decode(cryptedString string) (decoded string, cerr *ce.CustomError) {
	defer func() {
		if r := recover(); r != nil {
			decoded = ""
			cerr = &ce.CustomError{Title: "Unable to decode", Message: fmt.Sprintf("%v", r) + "\n" + legacyFormatHint}
		}
	}()

	s, err := hfcr.DecryptString(cryptedString, Passphrase)
	if err != nil {
		return "", &ce.CustomError{Title: "Unable to decode", Message: err.Error() + "\n" + legacyFormatHint}
	}
	return s, nil
}
