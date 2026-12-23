package executor

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

// GCM-specific guarantees: the ciphertext is authenticated, so tampering, garbage
// and the wrong passphrase are all reported as errors rather than yielding junk.

func TestDecodeRejectsTamperedCiphertext(t *testing.T) {
	withPassphrase(t, testPassphrase)
	enc, cerr := Encode("payload")
	if cerr != nil {
		t.Fatalf("Encode returned error: %s", cerr.Error())
	}

	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		t.Fatalf("Encode output is not valid Base64: %v", err)
	}
	raw[len(raw)-1] ^= 0x01
	tampered := base64.StdEncoding.EncodeToString(raw)

	if dec, cerr := Decode(tampered); cerr == nil {
		t.Errorf("expected Decode to reject tampered ciphertext, got %q", dec)
	}
}

func TestDecodeRejectsMalformedInput(t *testing.T) {
	withPassphrase(t, testPassphrase)

	cases := []struct{ name, in string }{
		{"not base64", "this is not base64!"},
		{"shorter than the salt", "AAAA"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, cerr := Decode(tc.in); cerr == nil {
				t.Errorf("expected Decode(%q) to fail", tc.in)
			}
		})
	}
}

func TestDecodeFileWithWrongPassphraseFails(t *testing.T) {
	withPassphrase(t, testPassphrase)
	quiet(t)
	keep(t, true)

	src := writeTempFile(t, "plain.txt", []byte("payload\n"))
	encPath := src + ".enc"
	if cerr := EncodeFile(src, encPath); cerr != nil {
		t.Fatalf("EncodeFile returned error: %s", cerr.Error())
	}

	withPassphrase(t, "some other passphrase")
	decPath := src + ".dec"
	if cerr := DecodeFile(encPath, decPath); cerr == nil {
		t.Fatal("expected DecodeFile with the wrong passphrase to fail")
	}
	if _, err := os.Stat(decPath); !os.IsNotExist(err) {
		t.Errorf("a failed decryption left %s behind (stat err %v)", decPath, err)
	}
}

// GCM cannot tell the wrong passphrase from the dropped AES-256-CFB format, so every
// decryption failure must point at encdec v1.8.0 or older.
func TestDecodeErrorsMentionLegacyBinary(t *testing.T) {
	withPassphrase(t, testPassphrase)
	quiet(t)
	keep(t, true)

	if _, cerr := Decode("AAAA"); cerr == nil || !strings.Contains(cerr.Error(), "v1.8.0 or older") {
		t.Errorf("string decode error lacks the legacy hint: %v", cerr)
	}

	src := writeTempFile(t, "legacy.txt", []byte("AAAA\n"))
	if cerr := DecodeFile(src, src+".dec"); cerr == nil || !strings.Contains(cerr.Error(), "v1.8.0 or older") {
		t.Errorf("file decode error lacks the legacy hint: %v", cerr)
	}
}
