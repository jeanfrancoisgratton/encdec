// encdec
// Écrit par J.F. Gratton <jean-francois@famillegratton.net>
// Orininal name: src/executor/stringencrypt.go

package executor

import (
	"fmt"

	ce "github.com/jeanfrancoisgratton/customError/v3"
	hfcr "github.com/jeanfrancoisgratton/helperFunctions/v6/crypto"
)

// Encode ciphers a string with Passphrase, using AES-256-GCM; the actual work is
// done by helperFunctions/crypto, we only translate its errors (and any panic)
// into a CustomError.
func Encode(string2encrypt string) (encoded string, cerr *ce.CustomError) {
	defer func() {
		if r := recover(); r != nil {
			encoded = ""
			cerr = &ce.CustomError{Title: "Unable to encode", Message: fmt.Sprintf("%v", r)}
		}
	}()

	s, err := hfcr.EncryptString(string2encrypt, Passphrase)
	if err != nil {
		return "", &ce.CustomError{Title: "Unable to encode", Message: err.Error()}
	}
	return s, nil
}
