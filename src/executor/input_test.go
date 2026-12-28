package executor

import (
	"errors"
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

// promptRecord is what withTerminal saw of the last prompt: its text ("" if none was
// shown) and whether a confirmation was requested.
type promptRecord struct {
	prompt  string
	confirm bool
}

// withTerminal stands in for the terminal: whether stdin is one, and what the user types
// at the prompt (or the error reading it, a confirmation mismatch included).
func withTerminal(t *testing.T, isTTY bool, typed string, err error) *promptRecord {
	t.Helper()
	prevTTY, prevRead := stdinIsTerminal, readHidden
	shown := new(promptRecord)
	stdinIsTerminal = func() bool { return isTTY }
	readHidden = func(prompt string, confirm bool) (string, error) {
		*shown = promptRecord{prompt, confirm}
		return typed, err
	}
	t.Cleanup(func() { stdinIsTerminal, readHidden = prevTTY, prevRead })
	return shown
}

func TestStringInputLiteral(t *testing.T) {
	withStdin(t, "should not be read")
	shown := withTerminal(t, true, "should not be prompted", nil)
	got, cerr := StringInput([]string{"plain value"}, false)
	if cerr != nil || got != "plain value" {
		t.Fatalf("got %q, %v; want %q", got, cerr, "plain value")
	}
	if shown.prompt != "" {
		t.Errorf("prompted (%q) although the string was given", shown.prompt)
	}
}

func TestStringInputStdin(t *testing.T) {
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
			// "-" reads stdin even when it is a terminal
			withTerminal(t, true, "should not be prompted", nil)
			got, cerr := StringInput([]string{StdinMarker}, tc.decoding)
			if cerr != nil {
				t.Fatalf("unexpected error: %s", cerr.Error())
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// No argument on a terminal: prompt, and take what is typed verbatim -- shell-special
// characters included, which is the whole point. Only the string to encrypt is confirmed.
func TestStringInputPrompts(t *testing.T) {
	cases := []struct {
		name, typed, want, prompt string
		decoding, confirm         bool
	}{
		{"encode", "My!Passw0rd; $HOME `x`", "My!Passw0rd; $HOME `x`", "String to encrypt: ", false, true},
		{"encode keeps spaces", "  spaced  ", "  spaced  ", "String to encrypt: ", false, true},
		{"decode trims whitespace", " AAECAwQF== ", "AAECAwQF==", "String to decrypt: ", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withStdin(t, "should not be read")
			shown := withTerminal(t, true, tc.typed, nil)
			got, cerr := StringInput(nil, tc.decoding)
			if cerr != nil {
				t.Fatalf("unexpected error: %s", cerr.Error())
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			if shown.prompt != tc.prompt {
				t.Errorf("prompt was %q, want %q", shown.prompt, tc.prompt)
			}
			if shown.confirm != tc.confirm {
				t.Errorf("confirmation requested = %v, want %v", shown.confirm, tc.confirm)
			}
		})
	}
}

// A prompt that cannot be read, or whose two entries never matched, is an error.
func TestStringInputPromptError(t *testing.T) {
	for _, err := range []error{errors.New("no tty"), errors.New("password confirmation does not match")} {
		withTerminal(t, true, "", err)
		if _, cerr := StringInput(nil, false); cerr == nil {
			t.Errorf("expected an error when the prompt fails with %q", err)
		}
	}
}

// No argument, but stdin is a pipe: nobody is there to answer a prompt, read stdin instead.
func TestStringInputNoArgReadsPipedStdin(t *testing.T) {
	withStdin(t, "piped\n")
	shown := withTerminal(t, false, "should not be prompted", nil)
	got, cerr := StringInput(nil, false)
	if cerr != nil || got != "piped" {
		t.Fatalf("got %q, %v; want %q", got, cerr, "piped")
	}
	if shown.prompt != "" {
		t.Errorf("prompted (%q) although stdin is not a terminal", shown.prompt)
	}
}

func TestPromptedRoundtrip(t *testing.T) {
	withPassphrase(t, testPassphrase)

	withTerminal(t, true, "My!Passw0rd;", nil)
	in, _ := StringInput(nil, false)
	enc, cerr := Encode(in)
	if cerr != nil {
		t.Fatalf("Encode: %s", cerr.Error())
	}
	withTerminal(t, true, enc, nil)
	in, _ = StringInput(nil, true)
	dec, cerr := Decode(in)
	if cerr != nil {
		t.Fatalf("Decode: %s", cerr.Error())
	}
	if dec != "My!Passw0rd;" {
		t.Errorf("got %q, want %q", dec, "My!Passw0rd;")
	}
}

func TestStdinRoundtrip(t *testing.T) {
	withPassphrase(t, testPassphrase)
	withTerminal(t, false, "", nil)

	withStdin(t, "piped secret\n")
	in, _ := StringInput(nil, false)
	enc, cerr := Encode(in)
	if cerr != nil {
		t.Fatalf("Encode: %s", cerr.Error())
	}
	withStdin(t, enc+"\n")
	in, _ = StringInput([]string{StdinMarker}, true)
	dec, cerr := Decode(in)
	if cerr != nil {
		t.Fatalf("Decode: %s", cerr.Error())
	}
	if dec != "piped secret" {
		t.Errorf("got %q, want %q", dec, "piped secret")
	}
}
