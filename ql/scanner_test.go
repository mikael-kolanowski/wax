package ql

import (
	"strings"
	"testing"
)

func TestOnePlusOne(t *testing.T) {
	expected := 2
	actual := 1 + 1
	if expected != actual {
		t.Errorf("expected %d, got %d", expected, actual)
	}
}

func TestEmptyString(t *testing.T) {
	scanner := scanner("")
	_, tok, _ := scanner.Next()

	if tok != EOF {
		t.Errorf("expected enpty input to yield EOF")
	}
}

func TestNumbers(t *testing.T) {
	cases := []struct {
		input       string
		expectedTok Token
		expectedLit string
	}{
		{"1337", Int, "1337"},
		{" 1337 ", Int, "1337"},
		{"3.14", Float, "3.14"},
		{"3.1415", Float, "3.1415"},
		{"1.5+4", Float, "1.5"},
	}

	for _, test := range cases {
		scanner := scanner(test.input)
		_, tok, lit := scanner.Next()

		if tok != test.expectedTok {
			t.Errorf("%s: expected token %v, got %v", test.input, test.expectedTok, tok)
		}
		if lit != test.expectedLit {
			t.Errorf("%s, expected literal %s, got %s", test.input, test.expectedLit, lit)
		}
	}
}

func TestIdent(t *testing.T) {
	cases := []struct {
		input       string
		expectedTok Token
		expectedLit string
	}{
		{"foo", Ident, "foo"},
		{"where", Where, "where"},
	}

	for _, test := range cases {
		scanner := scanner(test.input)
		_, tok, lit := scanner.Next()

		if tok != test.expectedTok {
			t.Errorf("%s: expected token %v, got %v", test.input, test.expectedTok, test.expectedLit)
		}
		if lit != test.expectedLit {
			t.Errorf("%s, expected literal %s, got %s", test.input, test.expectedLit, test.expectedLit)
		}
	}
}

func TestOnlySpaces(t *testing.T) {
	scanner := scanner("   ")

	assertTokensDetailed(t, scanner, []tokenExpectation{
		{
			kind: EOF,
			pos:  pos(1, 3),
		},
	})
}

func TestSequences(t *testing.T) {
	cases := []struct {
		input    string
		expected []tokenExpectation
	}{
		{"project name, age", []tokenExpectation{
			{kind: Project}, {kind: Ident, lit: "name"}, {kind: Comma}, {kind: Ident, lit: "age"}, {kind: EOF},
		}},
		{"<", []tokenExpectation{
			{kind: Less, lit: "<", pos: pos(1, 1)}, {kind: EOF},
		}},
		{"<=", []tokenExpectation{
			{kind: LessEqual, lit: "<=", pos: pos(1, 2)}, {kind: EOF, pos: pos(1, 2)},
		}},
		{">", []tokenExpectation{
			{kind: Greater, lit: ">", pos: pos(1, 1)}, {kind: EOF},
		}},
		{">=", []tokenExpectation{
			{kind: GreaterEqual, lit: ">=", pos: pos(1, 2)}, {kind: EOF, pos: pos(1, 2)},
		}},
		{"a<=b>=c<d>e", []tokenExpectation{
			{kind: Ident, lit: "a", pos: pos(1, 1)},
			{kind: LessEqual, lit: "<=", pos: pos(1, 3)},
			{kind: Ident, lit: "b", pos: pos(1, 4)},
			{kind: GreaterEqual, lit: ">=", pos: pos(1, 6)},
			{kind: Ident, lit: "c", pos: pos(1, 7)},
			{kind: Less, lit: "<", pos: pos(1, 8)},
			{kind: Ident, lit: "d", pos: pos(1, 9)},
			{kind: Greater, lit: ">", pos: pos(1, 10)},
			{kind: Ident, lit: "e", pos: pos(1, 11)},
			{kind: EOF, pos: pos(1, 11)},
		}},
		{"1.5+3", []tokenExpectation{
			{kind: Float, lit: "1.5"},
			{kind: Plus},
			{kind: Int, lit: "3"},
			{kind: EOF},
		}},
		{"where foo 1234", []tokenExpectation{
			{kind: Where, lit: "where", pos: pos(1, 1)},
			{kind: Ident, lit: "foo", pos: pos(1, 7)},
			{kind: Int, lit: "1234", pos: pos(1, 11)},
			{kind: EOF, pos: pos(1, 14)},
		}},
		{"1.5 + 3", []tokenExpectation{
			{kind: Float, lit: "1.5", pos: pos(1, 1)},
			{kind: Plus, pos: pos(1, 5)},
			{kind: Int, lit: "3", pos: pos(1, 7)},
			{kind: EOF, pos: pos(1, 7)},
		}},
		{"project name, capital", []tokenExpectation{
			{kind: Project},
			{kind: Ident, lit: "name"},
			{kind: Comma},
			{kind: Ident, lit: "capital"},
			{kind: EOF},
		}},
	}

	for _, test := range cases {
		scanner := scanner(test.input)
		assertTokensDetailed(t, scanner, test.expected)
	}
}

func scanner(input string) *Scanner {
	r := strings.NewReader(input)
	return NewScanner(r)
}

func pos(row, col int) Position {
	return Position{row, col}
}

func assertTokens(t *testing.T, s *Scanner, expected []Token) {
	t.Helper()

	var actual []Token
	for {
		_, tok, _ := s.Next()
		actual = append(actual, tok)
		if tok == EOF {
			break
		}
	}

	if len(actual) != len(expected) {
		t.Fatalf("expected and actual token sequences have different lengths!")
	}

	for i := range actual {
		var (
			actualToken   = actual[i]
			expectedToken = expected[i]
		)

		if actualToken != expectedToken {
			t.Errorf("token %d: expected: %v, actual: %v", i, expectedToken, actualToken)
		}
	}

}

type tokenExpectation struct {
	pos  Position
	kind Token
	lit  string
}

func assertTokensDetailed(t *testing.T, s *Scanner, expected []tokenExpectation) {
	t.Helper()

	type scannedToken struct {
		pos  Position
		kind Token
		lit  string
	}

	var actual []scannedToken
	for {
		pos, kind, lit := s.Next()
		actual = append(actual, scannedToken{pos, kind, lit})
		if kind == EOF {
			break
		}
	}

	if len(actual) != len(expected) {
		t.Fatalf("expected and actual token sequences have different lengths: expected %d, got %d", len(expected), len(actual))
	}

	for i := range actual {
		a := actual[i]
		e := expected[i]

		if a.kind != e.kind {
			t.Errorf("token %d: expected kind %v, actual %v", i, e.kind, a.kind)
		}
		if e.pos != (Position{}) && a.pos != e.pos {
			t.Errorf("token %d: expected position %v, actual %v", i, e.pos, a.pos)
		}
		if e.lit != "" && a.lit != e.lit {
			t.Errorf("token %d: expected literal %q, actual %q", i, e.lit, a.lit)
		}
	}
}
