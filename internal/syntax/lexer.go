package syntax

import (
	"fmt"
	"strings"
)

type Error struct {
	File   string
	Line   int
	Column int
	Msg    string
}

func (e *Error) Error() string {
	if e.File == "" {
		return fmt.Sprintf("%d:%d: %s", e.Line, e.Column, e.Msg)
	}
	return fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Msg)
}

type lexer struct {
	src     []byte
	file    string
	off     int
	line    int
	col     int
	canEnd  bool
	err     error
	pending []Token
}

func Lex(src []byte, file string) ([]Token, error) {
	l := &lexer{src: src, file: file, line: 1}
	var out []Token
	for {
		l.skipSpaceAndComments()
		if l.err != nil {
			return nil, l.err
		}
		if l.off >= len(l.src) {
			out = append(out, Token{Kind: EOF, Pos: Pos{l.line, l.col}, End: Pos{l.line, l.col}})
			return out, nil
		}
		tok := l.scan()
		if l.err != nil {
			return nil, l.err
		}
		out = append(out, tok)
		l.canEnd = tokenCanEnd(tok)
		if len(l.pending) > 0 {
			out = append(out, l.pending...)
			for _, pending := range l.pending {
				l.canEnd = tokenCanEnd(pending)
			}
			l.pending = nil
		}
	}
}

func (l *lexer) fail(pos Pos, format string, args ...any) {
	if l.err == nil {
		l.err = &Error{File: l.file, Line: pos.Line, Column: pos.Col, Msg: fmt.Sprintf(format, args...)}
	}
}

func (l *lexer) peek(n int) byte {
	if l.off+n >= len(l.src) {
		return 0
	}
	return l.src[l.off+n]
}

func (l *lexer) advance() byte {
	if l.off >= len(l.src) {
		return 0
	}
	b := l.src[l.off]
	l.off++
	if b == '\n' {
		l.line++
		l.col = 0
	} else {
		l.col++
	}
	return b
}

func (l *lexer) pos() Pos { return Pos{l.line, l.col} }

func (l *lexer) skipSpaceAndComments() {
	for l.off < len(l.src) {
		b := l.peek(0)
		if b == ' ' || b == '\t' || b == '\r' || b == '\n' || b == '\f' {
			l.advance()
			continue
		}
		if b == '#' {
			for l.off < len(l.src) && l.peek(0) != '\n' {
				l.advance()
			}
			continue
		}
		break
	}
}

func tokenCanEnd(t Token) bool {
	switch t.Kind {
	case Var, Number, String, QWords, Regex, RParen, RBracket, RBrace, Inc, Dec:
		return true
	default:
		return false
	}
}

func isIdentStart(b byte) bool {
	return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= 0x80
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || b >= '0' && b <= '9'
}

func (l *lexer) scan() Token {
	start := l.pos()
	b := l.peek(0)

	if b == '&' && (l.peek(1) == '&' || l.peek(1) == '=') {
		return l.scanOperator(start)
	}
	if b == '%' && l.peek(1) == '=' {
		return l.scanOperator(start)
	}
	if b == '$' || b == '@' || b == '%' || b == '&' {
		return l.scanSigil(start)
	}
	if b >= '0' && b <= '9' || b == '.' && l.peek(1) >= '0' && l.peek(1) <= '9' {
		return l.scanNumber(start)
	}
	if b == '\'' || b == '"' {
		return l.scanString(start, b)
	}
	if isIdentStart(b) {
		return l.scanIdent(start)
	}
	if b == '<' && l.peek(1) == '<' && !l.canEnd {
		if tok, ok := l.tryHeredoc(start); ok {
			return tok
		}
	}
	if b == '/' && !l.canEnd {
		return l.scanRegexLike(start, "m", b)
	}
	if b == '`' {
		l.fail(start, "backticks are not supported")
		return Token{Kind: EOF, Pos: start, End: start}
	}
	return l.scanOperator(start)
}

func (l *lexer) scanSigil(start Pos) Token {
	sigil := l.advance()
	text := string(sigil)

	if sigil == '$' && l.peek(0) == '#' {
		l.advance()
		text += "#"
		if isIdentStart(l.peek(0)) {
			name := l.readQualifiedName()
			text += name
			return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
		}
		return Token{Kind: Var, Text: "$#", Pos: start, End: l.pos(), StringValue: "$#"}
	}
	if sigil == '$' && l.peek(0) == '{' {
		return Token{Kind: Var, Text: "$", Pos: start, End: l.pos(), StringValue: "$"}
	}

	if sigil == '$' && l.peek(0) == '$' {
		// $$name / $$1 / $${...} scalar deref; bare $$ is the PID special var.
		if l.peek(1) == '{' || isIdentStart(l.peek(1)) || (l.peek(1) >= '0' && l.peek(1) <= '9') {
			l.advance()
			name := l.readQualifiedName()
			text := "$$" + name
			return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
		}
		l.advance()
		return Token{Kind: Var, Text: "$$", Pos: start, End: l.pos(), StringValue: "$$"}
	}
	if (sigil == '@' || sigil == '%') && l.peek(0) == '$' {
		l.advance()
		name := l.readQualifiedName()
		text := string(sigil) + "$" + name
		return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
	}
	if (sigil == '@' || sigil == '%') && l.peek(0) == '{' {
		return Token{Kind: Var, Text: string(sigil), Pos: start, End: l.pos(), StringValue: string(sigil)}
	}

	if sigil == '$' && l.peek(0) >= '0' && l.peek(0) <= '9' {
		for l.peek(0) >= '0' && l.peek(0) <= '9' {
			text += string(l.advance())
		}
		return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
	}

	if sigil == '$' && strings.ContainsRune("&'+@!?`.~", rune(l.peek(0))) {
		text += string(l.advance())
		return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
	}
	if sigil == '$' && l.peek(0) == '^' {
		l.advance()
		if l.off < len(l.src) {
			ch := l.src[l.off]
			if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_' {
				text += "^" + string(l.advance())
				return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
			}
		}
		l.fail(start, "invalid '$' variable")
		return Token{Kind: EOF, Pos: start, End: l.pos()}
	}
	if sigil == '@' && (l.peek(0) == '-' || l.peek(0) == '+') {
		text += string(l.advance())
		return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
	}
	if sigil == '%' && l.peek(0) == '+' {
		text += string(l.advance())
		return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
	}

	if isIdentStart(l.peek(0)) {
		name := l.readQualifiedName()
		text += name
		return Token{Kind: Var, Text: text, Pos: start, End: l.pos(), StringValue: text}
	}

	switch sigil {
	case '%':
		return Token{Kind: Percent, Text: "%", Pos: start, End: l.pos()}
	case '&':
		return Token{Kind: Amp, Text: "&", Pos: start, End: l.pos()}
	default:
		if sigil == '@' {
			switch l.peek(0) {
			case '*', '[', '{':
				l.fail(start, "postfix dereference is not supported")
				return Token{Kind: EOF, Pos: start, End: l.pos()}
			case '<', '>', '|', '#', '.', '^', '0':
				l.fail(start, "format is not supported")
				return Token{Kind: EOF, Pos: start, End: l.pos()}
			}
		}
		if sigil == '$' && (l.peek(0) == '*' || l.peek(0) == '#') {
			// $* is postfix deref-like, $# handled elsewhere but be safe
		}
		l.fail(start, "invalid %q variable", sigil)
		return Token{Kind: EOF, Pos: start, End: l.pos()}
	}
}

func (l *lexer) readQualifiedName() string {
	var b strings.Builder
	for isIdentPart(l.peek(0)) {
		b.WriteByte(l.advance())
	}
	for l.peek(0) == ':' && l.peek(1) == ':' {
		b.WriteByte(l.advance())
		b.WriteByte(l.advance())
		for isIdentPart(l.peek(0)) {
			b.WriteByte(l.advance())
		}
	}
	return b.String()
}

func (l *lexer) scanNumber(start Pos) Token {
	var b strings.Builder
	if l.peek(0) == '0' && (l.peek(1) == 'x' || l.peek(1) == 'X' || l.peek(1) == 'b' || l.peek(1) == 'B' || l.peek(1) == 'o' || l.peek(1) == 'O') {
		b.WriteByte(l.advance())
		b.WriteByte(l.advance())
		for isIdentPart(l.peek(0)) || l.peek(0) == '_' {
			b.WriteByte(l.advance())
		}
	} else {
		for l.peek(0) >= '0' && l.peek(0) <= '9' || l.peek(0) == '_' {
			b.WriteByte(l.advance())
		}
		if l.peek(0) == '.' && l.peek(1) != '.' {
			b.WriteByte(l.advance())
			for l.peek(0) >= '0' && l.peek(0) <= '9' || l.peek(0) == '_' {
				b.WriteByte(l.advance())
			}
		}
		if l.peek(0) == 'e' || l.peek(0) == 'E' {
			b.WriteByte(l.advance())
			if l.peek(0) == '+' || l.peek(0) == '-' {
				b.WriteByte(l.advance())
			}
			for l.peek(0) >= '0' && l.peek(0) <= '9' || l.peek(0) == '_' {
				b.WriteByte(l.advance())
			}
		}
	}
	text := b.String()
	return Token{Kind: Number, Text: text, Pos: start, End: l.pos()}
}

func (l *lexer) scanIdent(start Pos) Token {
	word := l.readQualifiedName()
	if word == "x" && l.peek(0) == '=' && l.peek(1) != '>' {
		l.advance()
		return Token{Kind: RepeatAssign, Text: "x=", Pos: start, End: l.pos()}
	}

	switch word {
	case "eq":
		return Token{Kind: EqStr, Text: word, Pos: start, End: l.pos()}
	case "ne":
		return Token{Kind: NeStr, Text: word, Pos: start, End: l.pos()}
	case "lt":
		return Token{Kind: LtStr, Text: word, Pos: start, End: l.pos()}
	case "le":
		return Token{Kind: LeStr, Text: word, Pos: start, End: l.pos()}
	case "gt":
		return Token{Kind: GtStr, Text: word, Pos: start, End: l.pos()}
	case "ge":
		return Token{Kind: GeStr, Text: word, Pos: start, End: l.pos()}
	case "cmp":
		return Token{Kind: CmpStr, Text: word, Pos: start, End: l.pos()}
	case "and":
		return Token{Kind: And, Text: word, Pos: start, End: l.pos()}
	case "or":
		return Token{Kind: Or, Text: word, Pos: start, End: l.pos()}
	}

	if word == "m" || word == "s" || word == "tr" || word == "y" || word == "qr" {
		if d := l.peek(0); isDelimiter(d) && d != '}' && d != ']' && d != ')' && !(d == '=' && l.peek(1) == '>') {
			return l.scanRegexLike(start, word, d)
		}
	}
	if word == "q" || word == "qq" || word == "qw" {
		if d := l.peek(0); isDelimiter(d) {
			return l.scanQuoteLike(start, word, d)
		}
	}
	return Token{Kind: Ident, Text: word, Pos: start, End: l.pos()}
}

func isDelimiter(b byte) bool {
	return strings.ContainsRune("/|!#%&*+,-.:;=?@^`~", rune(b)) || b == '(' || b == ')' || b == '[' || b == ']' || b == '{' || b == '}' || b == '<' || b == '>' || b == '\'' || b == '"'
}

func (l *lexer) scanString(start Pos, quote byte) Token {
	l.advance()
	var body strings.Builder
	for l.off < len(l.src) {
		b := l.peek(0)
		if b == quote {
			l.advance()
			return Token{Kind: String, Text: l.srcSlice(start, l.pos()), Pos: start, End: l.pos(), StringValue: body.String(), Quote: quote, Interpolate: quote == '"'}
		}
		if b == '\\' {
			body.WriteByte(l.advance())
			if l.off < len(l.src) {
				body.WriteByte(l.advance())
			}
			continue
		}
		body.WriteByte(l.advance())
	}
	l.fail(start, "unterminated string")
	return Token{Kind: EOF, Pos: start, End: l.pos()}
}

func (l *lexer) srcSlice(start, end Pos) string {
	// Token text is only diagnostic; use the original slice when practical.
	if start.Line == end.Line && start.Col >= 0 && end.Col >= start.Col {
		lineStart := 0
		line := 1
		for line < start.Line && lineStart < len(l.src) {
			for lineStart < len(l.src) && l.src[lineStart] != '\n' {
				lineStart++
			}
			if lineStart < len(l.src) {
				lineStart++
			}
			line++
		}
		if lineStart+end.Col <= len(l.src) {
			return string(l.src[lineStart+start.Col : lineStart+end.Col])
		}
	}
	return ""
}

func (l *lexer) scanQuoteLike(start Pos, word string, delim byte) Token {
	quote := byte('\'')
	if word == "qq" {
		quote = '"'
	}
	close := delim
	paired := delim == '(' || delim == '[' || delim == '{' || delim == '<'
	if paired {
		switch delim {
		case '(':
			close = ')'
		case '[':
			close = ']'
		case '{':
			close = '}'
		case '<':
			close = '>'
		}
	}
	depth := 0
	var body strings.Builder
	l.advance() // opening delimiter
	for l.off < len(l.src) {
		b := l.peek(0)
		if b == '\\' {
			body.WriteByte(l.advance())
			if l.off < len(l.src) {
				body.WriteByte(l.advance())
			}
			continue
		}
		if paired && b == delim {
			depth++
			body.WriteByte(l.advance())
			continue
		}
		if b == close {
			if paired && depth > 0 {
				depth--
				body.WriteByte(l.advance())
				continue
			}
			l.advance()
			if word == "qw" {
				words := strings.Fields(body.String())
				return Token{Kind: QWords, Text: "", Pos: start, End: l.pos(), Words: words}
			}
			return Token{Kind: String, Pos: start, End: l.pos(), StringValue: body.String(), Quote: quote, Interpolate: word == "qq"}
		}
		body.WriteByte(l.advance())
	}
	l.fail(start, "unterminated %s quote", word)
	return Token{Kind: EOF, Pos: start, End: l.pos()}
}

func (l *lexer) scanRegexLike(start Pos, op string, delim byte) Token {
	sections := 1
	if op == "s" || op == "tr" || op == "y" {
		sections = 2
	}
	parts := make([]string, 0, sections)
	l.advance() // opening delimiter
	for i := 0; i < sections; i++ {
		body, ok := l.scanDelimited(delim)
		if !ok {
			l.fail(start, "unterminated %s operator", op)
			return Token{Kind: EOF, Pos: start, End: l.pos()}
		}
		parts = append(parts, body)
	}
	var flags strings.Builder
	for l.peek(0) >= 'a' && l.peek(0) <= 'z' || l.peek(0) >= 'A' && l.peek(0) <= 'Z' {
		flags.WriteByte(l.advance())
	}
	tok := Token{Kind: Regex, Text: op, Pos: start, End: l.pos(), StringValue: parts[0], Flags: flags.String()}
	if len(parts) > 1 {
		tok.Replacement = parts[1]
	}
	return tok
}

func (l *lexer) scanDelimited(delim byte) (string, bool) {
	close := delim
	paired := delim == '(' || delim == '[' || delim == '{' || delim == '<'
	if paired {
		switch delim {
		case '(':
			close = ')'
		case '[':
			close = ']'
		case '{':
			close = '}'
		case '<':
			close = '>'
		}
	}
	depth := 0
	var body strings.Builder
	for l.off < len(l.src) {
		b := l.peek(0)
		if b == '\\' {
			body.WriteByte(l.advance())
			if l.off < len(l.src) {
				body.WriteByte(l.advance())
			}
			continue
		}
		if paired && b == delim {
			depth++
			body.WriteByte(l.advance())
			continue
		}
		if b == close {
			if paired && depth > 0 {
				depth--
				body.WriteByte(l.advance())
				continue
			}
			l.advance()
			return body.String(), true
		}
		body.WriteByte(l.advance())
	}
	return body.String(), false
}

func (l *lexer) tryHeredoc(start Pos) (Token, bool) {
	saveOff, saveLine, saveCol := l.off, l.line, l.col
	l.advance()
	l.advance()
	strip := false
	if l.peek(0) == '~' {
		strip = true
		l.advance()
	}
	for l.peek(0) == ' ' || l.peek(0) == '\t' {
		l.advance()
	}
	quote := byte(0)
	if l.peek(0) == '\'' || l.peek(0) == '"' {
		quote = l.advance()
	}
	var term strings.Builder
	for isIdentPart(l.peek(0)) {
		term.WriteByte(l.advance())
	}
	if term.Len() == 0 {
		l.off, l.line, l.col = saveOff, saveLine, saveCol
		return Token{}, false
	}
	if quote != 0 && l.peek(0) != quote {
		l.off, l.line, l.col = saveOff, saveLine, saveCol
		return Token{}, false
	}
	if quote != 0 {
		l.advance()
	}
	var semi *Token
	for l.off < len(l.src) && l.peek(0) != '\n' {
		if l.peek(0) == ';' && semi == nil {
			pos := l.pos()
			semi = &Token{Kind: Semicolon, Text: ";", Pos: pos, End: Pos{Line: pos.Line, Col: pos.Col + 1}}
		}
		l.advance()
	}
	if l.off < len(l.src) {
		l.advance()
	}
	var body strings.Builder
	for l.off < len(l.src) {
		lineStart := l.off
		for l.off < len(l.src) && l.peek(0) != '\n' {
			l.advance()
		}
		line := string(l.src[lineStart:l.off])
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == term.String() {
			if l.off < len(l.src) {
				l.advance()
			}
			if semi != nil {
				l.pending = []Token{*semi}
			}
			return Token{Kind: String, Pos: start, End: l.pos(), StringValue: body.String(), Quote: quote, Interpolate: quote != '\''}, true
		}
		if strip {
			line = trimmed
		}
		body.WriteString(line)
		body.WriteByte('\n')
		if l.off < len(l.src) {
			l.advance()
		}
	}
	l.off, l.line, l.col = saveOff, saveLine, saveCol
	l.fail(start, "unterminated heredoc %s", term.String())
	return Token{}, false
}

func (l *lexer) scanOperator(start Pos) Token {
	ops := []struct {
		text string
		kind Kind
	}{
		{"**=", PowAssign}, {"//=", DefOrAssign}, {"&&=", AndAssign}, {"||=", OrAssign}, {"<=>", CmpNum},
		{"<<=", LShiftAssign}, {">>=", RShiftAssign}, {"=~", MatchBind}, {"!~", NotMatchBind},
		{"++", Inc}, {"--", Dec}, {"+=", PlusAssign}, {"-=", MinusAssign}, {"*=", MulAssign},
		{"/=", DivAssign}, {"%=", ModAssign}, {".=", ConcatAssign}, {"&=", BAndAssign}, {"|=", BOrAssign},
		{"^=", BXorAssign}, {"**", Pow}, {"&&", And}, {"||", Or}, {"//", DefOr}, {"==", EqNum},
		{"!=", NeNum}, {"<=", Le}, {">=", Ge}, {"<<", LShift}, {">>", RShift}, {"->", Arrow},
		{"=>", FatArrow}, {"::", DoubleColon}, {"...", Range}, {"..", Range},
	}
	rest := l.src[l.off:]
	if strings.HasPrefix(string(rest), "~~") {
		l.fail(start, "smartmatch is not supported")
		for range "~~" {
			l.advance()
		}
		return Token{Kind: EOF, Pos: start, End: l.pos()}
	}
	for _, op := range ops {
		if strings.HasPrefix(string(rest), op.text) {
			for range op.text {
				l.advance()
			}
			return Token{Kind: op.kind, Text: op.text, Pos: start, End: l.pos()}
		}
	}
	b := l.advance()
	kind := map[byte]Kind{
		';': Semicolon, ',': Comma, '(': LParen, ')': RParen, '[': LBracket, ']': RBracket,
		'{': LBrace, '}': RBrace, ':': Colon, '=': Assign, '+': Plus, '-': Minus, '*': Star,
		'/': Slash, '%': Percent, '.': Concat, '!': Bang, '~': Tilde, '&': Amp, '|': Pipe,
		'^': Caret, '<': Lt, '>': Gt, '?': Question, '\\': Backslash,
	}[b]
	if kind == EOF {
		l.fail(start, "unexpected character %q", b)
		return Token{Kind: EOF, Pos: start, End: l.pos()}
	}
	return Token{Kind: kind, Text: string(b), Pos: start, End: l.pos()}
}
