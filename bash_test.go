package king

import (
	"bytes"
	"testing"

	"github.com/alecthomas/kong"
)

func compbTest(t *testing.T, completionfile, exe string) {
	// This can be tested in prolly way:
	//COMP_REPLY=() COMPREPLY="" COMP_WORDS=() COMP_CWORD=1  _myexe_completions ; echo "${COMPREPLY[*]}"
}

func TestBash(t *testing.T) {
	parser := kong.Must(&T{})
	b := &Bash{}
	b.Completion(parser.Model.Node, "myexe")
	b.Write()
}

func TestBashBoolWithEnvNoValueCompletion(t *testing.T) {
	parser := kong.Must(&T6{})
	b := &Bash{}
	b.Completion(parser.Model.Node, "t6")
	out := string(b.Out())

	// Boolean flags with env tags must not generate case entries
	// for value completion. The case pattern for a flag value
	// completion looks like: *'--verbose')
	if bytes.Contains(b.Out(), []byte("'--verbose')")) {
		t.Errorf("boolean flag --verbose should not have a value completion case entry, got:\n%s", out)
	}
	if bytes.Contains(b.Out(), []byte("'--insecure')")) {
		t.Errorf("boolean flag --insecure should not have a value completion case entry, got:\n%s", out)
	}

	// Non-boolean flag with env should still have a case entry.
	if !bytes.Contains(b.Out(), []byte("'--format')")) {
		t.Errorf("non-boolean flag --format should have a value completion case entry, got:\n%s", out)
	}
}
