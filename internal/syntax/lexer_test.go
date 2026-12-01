package syntax

import "testing"

func TestLexQuoteLike(t *testing.T) {
	toks, err := Lex([]byte("my @w = qw(alpha beta gamma);"), "test.pl")
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range toks {
		t.Logf("%s %q words=%v", tok.Kind, tok.Text, tok.Words)
	}
}

func TestLexRepeatAssign(t *testing.T) {
	toks, err := Lex([]byte("$s x= 2;"), "test.pl")
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range toks {
		t.Logf("%s %q", tok.Kind, tok.Text)
	}
	if toks[1].Kind != RepeatAssign {
		t.Fatalf("got %s, want x=", toks[1].Kind)
	}
}
