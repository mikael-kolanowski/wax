package ql

type Token int

const (
	EOF Token = iota
	Illegal

	Ident
	Int
	Float
	String

	Plus
	Minus
	Mul
	Div
	Comma
	Quote
	Pipe
	Greater
	GreaterEqual
	Less
	LessEqual

	keywords_beg
	Project
	Where
	Take
	Sort
	By
	Asc
	Desc
	Limit
	keywords_end
)

var tokens = [...]string{
	EOF:     "EOF",
	Illegal: "Illegal",
	Ident:   "Ident",
	Int:     "Int",
	Float:   "Float",
	String:  "String",

	Plus:         "+",
	Minus:        "-",
	Mul:          "*",
	Div:          "/",
	Pipe:         "|",
	Greater:      ">",
	GreaterEqual: ">=",
	Less:         "<",
	LessEqual:    "<=",

	Comma: ",",
	Quote: "\"",

	Project: "project",
	Where:   "where",
	Take:    "take",
	Sort:    "sort",
	Asc:     "asc",
	Desc:    "desc",
	By:      "by",
	Limit:   "limit",
}

var keywords map[string]Token

func init() {
	keywords = make(map[string]Token, keywords_end-(keywords_beg+1))
	for i := keywords_beg + 1; i < keywords_end; i++ {
		keywords[tokens[i]] = i
	}
}

func Lookup(ident string) Token {
	if tok, isKeyword := keywords[ident]; isKeyword {
		return tok
	}
	return Ident
}

func (t Token) String() string {
	return tokens[t]
}
