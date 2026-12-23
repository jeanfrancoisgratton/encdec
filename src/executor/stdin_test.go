package executor

import (
	"strings"
	"testing"
)

// withStdin temporarily replaces Stdin with the given content.
func withStdin(t *testing.T, content string) {
	t.Helper()
	prev := Stdin
	Stdin = strings.NewReader(content)
	t.Cleanup(func() { Stdin = prev })
}

func TestReadStringArgLiteral(t *testing.T) {
	withStdin(t, "should not be read")
	got, cerr := ReadStringArg("plain value", false)
	if cerr != nil || got != "plain value" {
		t.Fatalf("got %q, %v; want %q", got, cerr, "plain value")
	}
}

func TestReadStringArgStdin(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		decoding bool
		want     string
	}{
		{"encode no newline", "secret", false, "secret"},
		{"encode trailing LF", "secret\n", false, "secret"},
		{"encode trailing CRLF", "secret\r\n", false, "secret"},
		{"encode keeps inner and leading spaces", "  two words \n", false, "  two words "},
		{"encode multiline", "line1\nline2\n", false, "line1\nline2"},
		{"decode trims whitespace", "  AAECAwQF==\n", true, "AAECAwQF=="},
		{"empty", "", false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withStdin(t, tc.in)
			got, cerr := ReadStringArg(StdinMarker, tc.decoding)
			if cerr != nil {
				t.Fatalf("unexpected error: %s", cerr.Error())
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStdinRoundtrip(t *testing.T) {
	for _, gcm := range []bool{false, true} {
		withPassphrase(t, testPassphrase)
		prev := UseGCM
		UseGCM = gcm
		t.Cleanup(func() { UseGCM = prev })

		withStdin(t, "piped secret\n")
		in, _ := ReadStringArg(StdinMarker, false)
		enc, cerr := Encode(in)
		if cerr != nil {
			t.Fatalf("gcm=%v: Encode: %s", gcm, cerr.Error())
		}
		withStdin(t, enc+"\n")
		in, _ = ReadStringArg(StdinMarker, true)
		dec, cerr := Decode(in)
		if cerr != nil {
			t.Fatalf("gcm=%v: Decode: %s", gcm, cerr.Error())
		}
		if dec != "piped secret" {
			t.Errorf("gcm=%v: got %q, want %q", gcm, dec, "piped secret")
		}
	}
}
