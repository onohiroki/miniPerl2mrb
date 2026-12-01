package syntax

// Pos is a source position. Line is 1-based; Column is a 0-based byte offset.
type Pos struct {
	Line int
	Col  int
}

type Kind int

const (
	EOF Kind = iota
	Ident
	Var
	Number
	String
	QWords
	Semicolon
	Comma
	LParen
	RParen
	LBracket
	RBracket
	LBrace
	RBrace
	Colon
	DoubleColon
	Arrow
	Assign
	PlusAssign
	MinusAssign
	MulAssign
	DivAssign
	ModAssign
	PowAssign
	ConcatAssign
	RepeatAssign
	AndAssign
	OrAssign
	DefOrAssign
	LShiftAssign
	RShiftAssign
	BAndAssign
	BOrAssign
	BXorAssign
	Plus
	Minus
	Star
	Slash
	Percent
	Pow
	Concat
	Repeat
	Inc
	Dec
	Bang
	Tilde
	Amp
	Pipe
	Caret
	LShift
	RShift
	EqNum
	NeNum
	Lt
	Le
	Gt
	Ge
	CmpNum
	EqStr
	NeStr
	LtStr
	LeStr
	GtStr
	GeStr
	CmpStr
	And
	Or
	DefOr
	MatchBind
	NotMatchBind
	Question
	Backslash
	Range
	FatArrow
	Regex
)

func (k Kind) String() string {
	names := [...]string{
		"eof", "ident", "var", "number", "string", "qwords",
		";", ",", "(", ")", "[", "]", "{", "}", ":", "::", "->",
		"=", "+=", "-=", "*=", "/=", "%=", "**=", ".=", "x=", "&&=", "||=", "//=", "<<=", ">>=", "&=", "|=", "^=",
		"+", "-", "*", "/", "%", "**", ".", "x", "++", "--", "!", "~", "&", "|", "^", "<<", ">>",
		"==", "!=", "<", "<=", ">", ">=", "<=>", "eq", "ne", "lt", "le", "gt", "ge", "cmp",
		"&&", "||", "//", "=~", "!~", "?", "\\", "..", "=>", "regex",
	}
	if int(k) < len(names) {
		return names[k]
	}
	return "unknown"
}

type Token struct {
	Kind Kind
	Text string
	Pos  Pos
	End  Pos

	// String tokens carry the unquoted body. Quote is 0 for heredoc/q,
	// '\'' for single-quoted, or '"' for double-quoted.
	StringValue string
	Quote       byte
	Interpolate bool
	Words       []string

	// Regex tokens use Text for the operator (m, qr, s, tr, or y),
	// StringValue for the pattern, and Replacement for s/// and tr///.
	Replacement string
	Flags       string
}
