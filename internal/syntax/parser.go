package syntax

import (
	"fmt"
	"strconv"
	"strings"
)

type parser struct {
	toks []Token
	i    int
	file string
	err  error
}

func Parse(src []byte, file string) (*Program, error) {
	toks, err := Lex(src, file)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, file: file}
	body := p.parseStatements(EOF)
	if p.err != nil {
		return nil, p.err
	}
	return &Program{Body: body}, nil
}

func ParseExpr(src string) (Expr, error) {
	toks, err := Lex([]byte(src), "(subst-e)")
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, file: "(subst-e)"}
	expr := p.parseExpr(0)
	if p.err != nil {
		return nil, p.err
	}
	return expr, nil
}

func (p *parser) cur() Token { return p.toks[p.i] }
func (p *parser) peek(n int) Token {
	i := p.i + n
	if i >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[i]
}
func (p *parser) next() Token {
	t := p.cur()
	if p.i < len(p.toks)-1 {
		p.i++
	}
	return t
}
func (p *parser) accept(k Kind) Token {
	if p.cur().Kind == k {
		return p.next()
	}
	return Token{}
}
func (p *parser) expect(k Kind, what string) Token {
	if p.cur().Kind != k {
		p.fail(p.cur().Pos, "expected %s, got %s", what, p.describe(p.cur()))
		return Token{}
	}
	return p.next()
}
func (p *parser) describe(t Token) string {
	if t.Kind == EOF {
		return "end of file"
	}
	if t.Text != "" {
		return t.Text
	}
	return t.Kind.String()
}
func (p *parser) fail(pos Pos, format string, args ...any) {
	if p.err == nil {
		p.err = &Error{File: p.file, Line: pos.Line, Column: pos.Col, Msg: fmt.Sprintf(format, args...)}
	}
}
func (p *parser) isIdent(word string) bool {
	return p.cur().Kind == Ident && p.cur().Text == word
}
func (p *parser) eatIdent(word string) bool {
	if p.isIdent(word) {
		p.next()
		return true
	}
	return false
}

func (p *parser) parseStatements(stop Kind) []Stmt {
	var out []Stmt
	for p.err == nil && p.cur().Kind != stop && p.cur().Kind != EOF {
		if p.accept(Semicolon).Kind != EOF {
			continue
		}
		st := p.parseStmt()
		if st != nil {
			out = append(out, st)
		}
	}
	return out
}

func (p *parser) parseStmt() Stmt {
	start := p.cur().Pos
	if p.cur().Kind == Ident && p.peek(1).Kind == Colon {
		label := p.cur().Text
		switch p.peek(2).Text {
		case "for", "foreach", "while", "until":
			p.i += 2
			if p.isIdent("while") || p.isIdent("until") {
				st := p.parseWhile(start)
				if w, ok := st.(*WhileStmt); ok {
					w.Label = label
				}
				return st
			}
			st := p.parseFor(start)
			if f, ok := st.(*ForeachStmt); ok {
				f.Label = label
			}
			if f, ok := st.(*ForStmt); ok {
				f.Label = label
			}
			return st
		}
	}
	if p.isIdent("my") {
		return p.finishSimple(p.parseMy(start))
	}
	if p.isIdent("our") {
		return p.finishSimple(p.parseOur(start))
	}
	if p.isIdent("use") {
		return p.finishSimple(p.parseUse(start))
	}
	if p.isIdent("if") || p.isIdent("unless") {
		return p.parseIf(start)
	}
	if p.isIdent("while") || p.isIdent("until") {
		return p.parseWhile(start)
	}
	if p.isIdent("for") || p.isIdent("foreach") {
		return p.parseFor(start)
	}
	if p.isIdent("last") || p.isIdent("next") || p.isIdent("redo") {
		kind := p.next().Text
		label := ""
		if p.cur().Kind == Ident && !isModifier(p.cur()) {
			label = p.next().Text
		}
		return p.finishSimple(&JumpStmt{node: node{start}, Kind: kind, Label: label})
	}
	if p.cur().Kind == LBrace {
		body := p.parseBlock()
		p.accept(Semicolon)
		return &BlockStmt{node: node{start}, Body: body}
	}
	if p.isIdent("package") {
		p.next()
		name := p.expect(Ident, "package name").Text
		return p.finishSimple(&PackageStmt{node: node{start}, Name: name})
	}
	if p.isIdent("return") {
		p.next()
		var value Expr
		if p.cur().Kind != Semicolon && p.cur().Kind != RBrace {
			value = p.parseExpr(0)
		}
		return p.finishSimple(&ReturnStmt{node: node{start}, Value: value})
	}
	if p.isIdent("sub") {
		return p.parseSub(start)
	}
	if p.isIdent("do") {
		return p.parseDo(start)
	}
	if p.isIdent("eval") {
		return p.parseEval(start)
	}
	if p.isIdent("BEGIN") || p.isIdent("END") {
		kind := p.next().Text
		if kind == "END" {
			p.fail(start, "END is not supported")
			return nil
		}
		body := p.parseBlock()
		return &BeginStmt{node: node{start}, Body: body}
	}

	x := p.parseCommaExpr()
	st := Stmt(&ExprStmt{node: node{start}, X: x})
	return p.finishSimple(st)
}

func (p *parser) finishSimple(st Stmt) Stmt {
	if p.err != nil {
		return st
	}
	st = p.applyModifiers(st)
	if p.err == nil {
		if p.accept(Semicolon).Kind == EOF && p.cur().Kind != RBrace && p.cur().Kind != EOF {
			p.expect(Semicolon, ";")
		}
	}
	return st
}

func (p *parser) applyModifiers(st Stmt) Stmt {
	for p.err == nil {
		if p.isIdent("if") || p.isIdent("unless") {
			pos := p.next().Pos
			unless := p.toks[p.i-1].Text == "unless"
			var cond Expr
			if p.accept(LParen).Kind != EOF {
				cond = p.parseExpr(0)
				p.expect(RParen, ")")
			} else {
				cond = p.parseExpr(0)
			}
			st = &IfStmt{node: node{pos}, Cond: cond, Then: []Stmt{st}, Unless: unless}
			continue
		}
		if p.isIdent("while") || p.isIdent("until") {
			pos := p.next().Pos
			until := p.toks[p.i-1].Text == "until"
			var cond Expr
			if p.accept(LParen).Kind != EOF {
				cond = p.parseExpr(0)
				p.expect(RParen, ")")
			} else {
				cond = p.parseExpr(0)
			}
			st = &WhileStmt{node: node{pos}, Cond: cond, Body: []Stmt{st}, Until: until}
			continue
		}
		if p.isIdent("for") || p.isIdent("foreach") {
			pos := p.next().Pos
			var list Expr
			if p.accept(LParen).Kind != EOF {
				list = p.parseExpr(0)
				p.expect(RParen, ")")
			} else {
				list = p.parseExpr(0)
			}
			st = &ForeachStmt{node: node{pos}, List: list, Body: []Stmt{st}}
			continue
		}
		break
	}
	return st
}

func (p *parser) parseBlock() []Stmt {
	p.expect(LBrace, "{")
	body := p.parseStatements(RBrace)
	p.expect(RBrace, "}")
	return body
}

func (p *parser) parseMy(pos Pos) Stmt {
	p.next()
	var decls []*VarExpr
	listDecl := false
	if p.accept(LParen).Kind != EOF {
		listDecl = true
		for p.err == nil && p.cur().Kind != RParen {
			v := p.parseVarToken()
			if v != nil {
				decls = append(decls, v)
			}
			if p.accept(Comma).Kind == EOF {
				break
			}
		}
		p.expect(RParen, ")")
	} else {
		decls = append(decls, p.parseVarToken())
	}
	var value Expr
	hasInit := false
	if p.accept(Assign).Kind != EOF {
		hasInit = true
		value = p.parseExpr(0)
	}
	return &MyStmt{node: node{pos}, Decls: decls, Value: value, HasInit: hasInit, ListDecl: listDecl}
}

func (p *parser) parseOur(pos Pos) Stmt {
	p.next()
	var decls []*VarExpr
	if p.accept(LParen).Kind != EOF {
		for p.err == nil && p.cur().Kind != RParen {
			decls = append(decls, p.parseVarToken())
			if p.accept(Comma).Kind == EOF {
				break
			}
		}
		p.expect(RParen, ")")
	} else {
		decls = append(decls, p.parseVarToken())
	}
	var value Expr
	if p.accept(Assign).Kind != EOF {
		value = p.parseExpr(0)
	}
	return &OurStmt{node: node{pos}, Decls: decls, Value: value}
}

func (p *parser) parseVarToken() *VarExpr {
	t := p.cur()
	if t.Kind != Var {
		p.fail(t.Pos, "expected variable, got %s", p.describe(t))
		return nil
	}
	p.next()
	return varFromToken(t)
}

func varFromToken(t Token) *VarExpr {
	text := t.StringValue
	if text == "" {
		text = t.Text
	}
	if text == "" {
		return &VarExpr{node: node{t.Pos}, Sigil: '$', Name: text}
	}
	if len(text) == 1 && (text[0] == '$' || text[0] == '@' || text[0] == '%' || text[0] == '&') {
		return &VarExpr{node: node{t.Pos}, Sigil: text[0], Name: ""}
	}
	sigil := text[0]
	name := text[1:]
	if sigil == '$' && name == "$" {
		return &VarExpr{node: node{t.Pos}, Sigil: '$', Name: "$"}
	}
	deref := false
	if strings.HasPrefix(name, "$") {
		deref = true
		name = name[1:]
	}
	pkg := ""
	if idx := strings.LastIndex(name, "::"); idx >= 0 {
		pkg = name[:idx]
		name = name[idx+2:]
	}
	return &VarExpr{node: node{t.Pos}, Sigil: sigil, Name: name, Package: pkg, Deref: deref}
}

func (p *parser) parseModuleName() string {
	if p.cur().Kind == String {
		t := p.next()
		if t.Text != "" {
			return t.Text
		}
		return t.StringValue
	}
	if p.cur().Kind != Ident {
		return ""
	}
	name := p.next().Text
	for p.cur().Kind == DoubleColon && p.peek(1).Kind == Ident {
		p.next()
		name += "::" + p.next().Text
	}
	return name
}

func (p *parser) parseUse(pos Pos) Stmt {
	p.next()
	module := p.parseModuleName()
	if module == "" {
		p.fail(p.cur().Pos, "expected module name")
		return nil
	}
	if module == "overload" {
		p.fail(pos, "overload is not supported")
		return nil
	}
	var args []Expr
	if p.accept(LParen).Kind != EOF {
		for p.err == nil && p.cur().Kind != RParen && p.cur().Kind != EOF {
			args = append(args, p.parseExpr(0))
			if p.accept(Comma).Kind == EOF {
				break
			}
		}
		p.expect(RParen, ")")
	} else {
		for p.err == nil && p.cur().Kind != Semicolon && p.cur().Kind != RBrace && p.cur().Kind != EOF {
			args = append(args, p.parseExpr(0))
			if p.accept(Comma).Kind == EOF {
				break
			}
		}
	}
	return &UseStmt{node: node{pos}, Module: module, Args: args}
}

func (p *parser) parseIf(pos Pos) Stmt {
	keyword := p.next().Text
	p.expect(LParen, "(")
	cond := p.parseExpr(0)
	p.expect(RParen, ")")
	then := p.parseBlock()
	st := &IfStmt{node: node{pos}, Cond: cond, Then: then, Unless: keyword == "unless"}
	for p.eatIdent("elsif") {
		branchPos := p.toks[p.i-1].Pos
		p.expect(LParen, "(")
		c := p.parseExpr(0)
		p.expect(RParen, ")")
		b := p.parseBlock()
		st.Elifs = append(st.Elifs, IfBranch{Cond: c, Body: b, Pos: branchPos})
	}
	if p.eatIdent("else") {
		st.Else = p.parseBlock()
	}
	p.accept(Semicolon)
	return st
}

func (p *parser) parseWhile(pos Pos) Stmt {
	keyword := p.next().Text
	p.expect(LParen, "(")
	cond := p.parseExpr(0)
	p.expect(RParen, ")")
	body := p.parseBlock()
	p.accept(Semicolon)
	return &WhileStmt{node: node{pos}, Cond: cond, Body: body, Until: keyword == "until"}
}

func (p *parser) parseFor(pos Pos) Stmt {
	p.next()
	if p.isIdent("my") {
		p.next()
		v := p.parseVarToken()
		p.expect(LParen, "(")
		list := p.parseExpr(0)
		p.expect(RParen, ")")
		body := p.parseBlock()
		p.accept(Semicolon)
		return &ForeachStmt{node: node{pos}, Var: v, Decl: true, List: list, Body: body}
	}
	if p.cur().Kind != LParen {
		if p.cur().Kind == Var {
			p.fail(p.cur().Pos, "for/foreach loop variable must be declared with my")
		} else {
			p.fail(p.cur().Pos, "expected ( after for")
		}
		return nil
	}
	if p.looksLikeCFor() {
		p.next()
		var init Stmt
		if p.isIdent("my") {
			init = p.parseMy(p.cur().Pos)
		} else if p.cur().Kind != Semicolon {
			x := p.parseExpr(0)
			init = &ExprStmt{node: node{x.Pos()}, X: x}
		}
		p.expect(Semicolon, ";")
		var cond Expr
		if p.cur().Kind != Semicolon {
			cond = p.parseExpr(0)
		}
		p.expect(Semicolon, ";")
		var step Stmt
		if p.cur().Kind != RParen {
			x := p.parseExpr(0)
			step = &ExprStmt{node: node{x.Pos()}, X: x}
		}
		p.expect(RParen, ")")
		body := p.parseBlock()
		p.accept(Semicolon)
		return &ForStmt{node: node{pos}, Init: init, Cond: cond, Step: step, Body: body}
	}
	p.next()
	list := p.parseExpr(0)
	p.expect(RParen, ")")
	body := p.parseBlock()
	p.accept(Semicolon)
	return &ForeachStmt{node: node{pos}, List: list, Body: body}
}

func (p *parser) looksLikeCFor() bool {
	depth := 0
	for i := p.i; i < len(p.toks); i++ {
		switch p.toks[i].Kind {
		case LParen, LBracket, LBrace:
			depth++
		case RParen, RBracket, RBrace:
			depth--
			if depth == 0 {
				return false
			}
		case Semicolon:
			if depth == 1 {
				return true
			}
		}
	}
	return false
}

func (p *parser) parseSub(pos Pos) Stmt {
	if p.peek(1).Kind == Ident && p.peek(2).Kind == LBrace {
		name := p.peek(1).Text
		if name == "AUTOLOAD" {
			p.fail(pos, "AUTOLOAD is not supported")
			return nil
		}
		p.i += 2
		body := p.parseBlock()
		return &SubStmt{node: node{pos}, Name: name, Body: body}
	}
	p.fail(pos, "named subroutines are not supported yet")
	return nil
}

func (p *parser) parseDo(pos Pos) Stmt {
	p.next()
	if p.cur().Kind != LBrace {
		p.fail(pos, "do requires a block")
		return nil
	}
	body := p.parseBlock()
	loop := false
	until := false
	var cond Expr
	if p.isIdent("while") || p.isIdent("until") {
		until = p.isIdent("until")
		p.next()
		p.expect(LParen, "(")
		cond = p.parseExpr(0)
		p.expect(RParen, ")")
		loop = true
	}
	p.accept(Semicolon)
	return &DoStmt{node: node{pos}, Body: body, Cond: cond, Loop: loop, Until: until}
}

func (p *parser) parseEval(pos Pos) Stmt {
	p.next()
	if p.cur().Kind != LBrace {
		p.fail(pos, "string eval is not supported")
		return nil
	}
	body := p.parseBlock()
	p.accept(Semicolon)
	return &EvalStmt{node: node{pos}, Body: body}
}

func (p *parser) parseCommaExpr() Expr {
	first := p.parseExpr(0)
	if p.accept(Comma).Kind == EOF {
		return first
	}
	elems := []Expr{first}
	for p.err == nil && p.cur().Kind != Semicolon && p.cur().Kind != RParen && p.cur().Kind != RBrace && p.cur().Kind != EOF {
		item := p.parseExpr(0)
		if p.accept(FatArrow).Kind != EOF {
			value := p.parseExpr(0)
			item = &PairExpr{node: node{item.Pos()}, Key: item, Value: value}
		}
		elems = append(elems, item)
		if p.accept(Comma).Kind == EOF {
			break
		}
	}
	return &ListExpr{node: node{first.Pos()}, Elems: elems}
}

func (p *parser) parseExpr(minPrec int) Expr {
	return p.parseAssign(minPrec)
}

func (p *parser) parseAssign(minPrec int) Expr {
	left := p.parseTernary()
	if left == nil || p.err != nil {
		return left
	}
	op := assignKind(p.cur().Kind)
	if op != "" && minPrec == 0 {
		p.next()
		right := p.parseAssign(0)
		targets := []Expr{left}
		if list, ok := left.(*ListExpr); ok {
			targets = list.Elems
		}
		return &AssignExpr{node: node{left.Pos()}, Op: op, Targets: targets, Value: right}
	}
	return left
}

func assignKind(k Kind) string {
	switch k {
	case Assign:
		return "="
	case PlusAssign:
		return "+="
	case MinusAssign:
		return "-="
	case MulAssign:
		return "*="
	case DivAssign:
		return "/="
	case ModAssign:
		return "%="
	case PowAssign:
		return "**="
	case ConcatAssign:
		return ".="
	case RepeatAssign:
		return "x="
	case AndAssign:
		return "&&="
	case OrAssign:
		return "||="
	case DefOrAssign:
		return "//="
	case LShiftAssign:
		return "<<="
	case RShiftAssign:
		return ">>="
	case BAndAssign:
		return "&="
	case BOrAssign:
		return "|="
	case BXorAssign:
		return "^="
	}
	return ""
}

func (p *parser) parseTernary() Expr {
	cond := p.parseBinary(0)
	if cond == nil || p.err != nil {
		return cond
	}
	if p.accept(Question).Kind != EOF {
		yes := p.parseExpr(0)
		if yes == nil || p.err != nil {
			return nil
		}
		p.expect(Colon, ":")
		no := p.parseTernary()
		if no == nil {
			return nil
		}
		return &TernaryExpr{node: node{cond.Pos()}, Cond: cond, Yes: yes, No: no}
	}
	return cond
}

func binaryPrec(t Token) int {
	switch t.Kind {
	case Or:
		if t.Text == "||" {
			return 20
		}
		return 5
	case And:
		if t.Text == "&&" {
			return 25
		}
		return 10
	case Amp:
		return 36
	case Range:
		return 15
	case DefOr:
		return 21
	case Pipe:
		return 34
	case Caret:
		return 35
	case EqNum, NeNum, CmpNum, EqStr, NeStr, CmpStr, Lt, Le, Gt, Ge, LtStr, LeStr, GtStr, GeStr, MatchBind, NotMatchBind:
		return 30
	case LShift, RShift:
		return 40
	case Plus, Minus:
		return 50
	case Star, Slash, Percent, Concat:
		return 60
	case Pow:
		return 70
	}
	if t.Kind == Ident {
		switch t.Text {
		case "or":
			return 5
		case "and":
			return 10
		case "xor":
			return 8
		case "x":
			return 60
		}
	}
	return -1
}

func (p *parser) parseBinary(minPrec int) Expr {
	left := p.parseUnary()
	if left == nil || p.err != nil {
		return left
	}
	for p.err == nil {
		prec := binaryPrec(p.cur())
		if prec < minPrec {
			break
		}
		opTok := p.next()
		op := opTok.Text
		if op == "" {
			op = opTok.Kind.String()
		}
		nextMin := prec + 1
		if opTok.Kind == Pow {
			nextMin = prec
		}
		right := p.parseBinary(nextMin)
		if right == nil {
			return nil
		}
		if opTok.Kind == Range {
			left = &RangeExpr{node: node{left.Pos()}, Left: left, Right: right, Op: op}
		} else {
			left = &BinaryExpr{node: node{left.Pos()}, Op: op, Left: left, Right: right}
		}
	}
	return left
}

func (p *parser) parseUnary() Expr {
	if p.cur().Kind == Inc || p.cur().Kind == Dec {
		t := p.next()
		x := p.parseUnary()
		return &IncExpr{node: node{t.Pos}, Op: t.Text, Target: x, Prefix: true}
	}
	if p.cur().Kind == Minus && p.peek(1).Kind == Ident {
		name := p.peek(1).Text
		if len(name) == 1 && strings.ContainsRune("efdrwxsztlbcpugkTBMAC", rune(name[0])) {
			next := p.peek(2).Kind
			if next == String || next == Var || next == LParen || next == Ident {
				p.fail(p.cur().Pos, "file tests are not supported")
				return nil
			}
		}
	}
	if p.cur().Kind == Bang || p.cur().Kind == Tilde || p.cur().Kind == Plus || p.cur().Kind == Minus {
		t := p.next()
		x := p.parseUnary()
		return &UnaryExpr{node: node{t.Pos}, Op: t.Text, X: x}
	}
	if p.cur().Kind == Backslash {
		t := p.next()
		x := p.parseUnary()
		return &RefExpr{node: node{t.Pos}, X: x}
	}
	if p.isIdent("not") {
		t := p.next()
		x := p.parseUnary()
		return &UnaryExpr{node: node{t.Pos}, Op: "not", X: x}
	}
	if p.cur().Kind == Ident && isBuiltin(p.cur().Text) {
		if p.peek(1).Kind != FatArrow && p.peek(1).Kind != Arrow {
			return p.parseBuiltinCall(p.cur().Pos, p.next().Text)
		}
	}
	return p.parsePostfix()
}

func (p *parser) parsePostfix() Expr {
	x := p.parsePrimary()
	for p.err == nil {
		if v, ok := x.(*VarExpr); ok && v.Name == "" && (v.Sigil == '@' || v.Sigil == '%' || v.Sigil == '$') && p.cur().Kind == LBrace {
			pos := p.next().Pos
			if v.Sigil == '$' && p.cur().Kind == Ident {
				t := p.next()
				p.expect(RBrace, "}")
				x = &VarExpr{node: node{pos}, Sigil: '$', Name: t.Text}
			} else {
				base := p.parseExpr(0)
				p.expect(RBrace, "}")
				x = &VarExpr{node: node{pos}, Sigil: v.Sigil, Deref: true, Base: base}
			}
			continue
		}
		if p.cur().Kind == LBracket {
			if v, ok := x.(*VarExpr); ok && v.Sigil == '@' {
				pos := p.next().Pos
				indices := p.parseExprList(RBracket)
				p.expect(RBracket, "]")
				x = &SliceExpr{node: node{pos}, Base: x, Indices: indices}
			} else {
				pos := p.next().Pos
				index := p.parseExpr(0)
				p.expect(RBracket, "]")
				x = &IndexExpr{node: node{pos}, Base: x, Index: index}
			}
			continue
		}
		isLastIndex := false
		if v, ok := x.(*VarExpr); ok {
			isLastIndex = v.Sigil == '$' && v.Name == "#"
		}
		if p.cur().Kind == LBrace && !isLastIndex {
			if v, ok := x.(*VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') {
				p.fail(p.cur().Pos, "hash slice is not supported")
				return nil
			}
			canHashIndex := false
			switch x.(type) {
			case *VarExpr, *IndexExpr, *HashIndexExpr:
				canHashIndex = true
			}
			if canHashIndex {
				pos := p.next().Pos
				var key Expr
				if p.cur().Kind == Ident {
					t := p.next()
					key = &LiteralExpr{node: node{t.Pos}, Value: t.Text}
				} else {
					key = p.parseExpr(0)
				}
				p.expect(RBrace, "}")
				x = &HashIndexExpr{node: node{pos}, Base: x, Key: key}
				continue
			}
		}
		if v, ok := x.(*VarExpr); ok && v.Sigil == '$' && v.Name == "#" {
			if p.cur().Kind == Var {
				y := p.parsePrimary()
				x = &UnaryExpr{node: node{v.Pos()}, Op: "lastidx", X: y}
				continue
			}
			if p.cur().Kind == LBrace {
				p.next()
				y := p.parseExpr(0)
				p.expect(RBrace, "}")
				x = &UnaryExpr{node: node{v.Pos()}, Op: "lastidx", X: y}
				continue
			}
		}
		if p.cur().Kind == Arrow {
			pos := p.next().Pos
			switch p.cur().Kind {
			case LBrace:
				p.next()
				var key Expr
				if p.cur().Kind == Ident {
					t := p.next()
					key = &LiteralExpr{node: node{t.Pos}, Value: t.Text}
				} else {
					key = p.parseExpr(0)
				}
				p.expect(RBrace, "}")
				x = &HashIndexExpr{node: node{pos}, Base: x, Key: key}
			case LBracket:
				p.next()
				index := p.parseExpr(0)
				p.expect(RBracket, "]")
				x = &IndexExpr{node: node{pos}, Base: x, Index: index}
			case LParen:
				p.next()
				args := p.parseExprList(RParen)
				p.expect(RParen, ")")
				x = &MethodCallExpr{node: node{pos}, Receiver: x, Args: args}
			case Ident:
				name := p.next().Text
				var args []Expr
				if p.accept(LParen).Kind != EOF {
					args = p.parseExprList(RParen)
					p.expect(RParen, ")")
				}
				x = &MethodCallExpr{node: node{pos}, Receiver: x, Name: name, Args: args}
			default:
				if p.cur().Kind == Star || p.cur().Kind == Var && (strings.HasPrefix(p.cur().Text, "@") || strings.HasPrefix(p.cur().Text, "$") || strings.HasPrefix(p.cur().Text, "%")) {
					p.fail(pos, "postfix dereference is not supported")
					return nil
				}
				p.fail(pos, "expected method, {, [, or ( after ->")
			}
			continue
		}
		if p.cur().Kind == Inc || p.cur().Kind == Dec {
			t := p.next()
			x = &IncExpr{node: node{t.Pos}, Op: t.Text, Target: x, Prefix: false}
			continue
		}
		break
	}
	return x
}

func (p *parser) parseExprList(stop Kind) []Expr {
	var out []Expr
	for p.err == nil && p.cur().Kind != stop && p.cur().Kind != EOF {
		first := p.parseExpr(0)
		if p.accept(FatArrow).Kind != EOF {
			value := p.parseExpr(0)
			out = append(out, &PairExpr{node: node{first.Pos()}, Key: first, Value: value})
		} else {
			out = append(out, first)
		}
		if p.accept(Comma).Kind == EOF {
			break
		}
	}
	return out
}

func (p *parser) parsePrimary() Expr {
	t := p.cur()
	switch t.Kind {
	case Regex:
		p.next()
		if err := validateRegexFlags(t.Text, t.Flags); err != "" {
			p.fail(t.Pos, "%s", err)
			return nil
		}
		switch t.Text {
		case "s":
			return &SubstExpr{node: node{t.Pos}, Pattern: t.StringValue, Replacement: t.Replacement, Flags: t.Flags}
		case "tr", "y":
			return &TranslitExpr{node: node{t.Pos}, Pattern: t.StringValue, Replacement: t.Replacement, Flags: t.Flags}
		case "qr":
			return &RegexExpr{node: node{t.Pos}, Pattern: t.StringValue, Flags: t.Flags, Compiled: true}
		default:
			return &RegexExpr{node: node{t.Pos}, Pattern: t.StringValue, Flags: t.Flags}
		}
	case Number:
		p.next()
		return &LiteralExpr{node: node{t.Pos}, Value: parseNumber(t.Text)}
	case String:
		p.next()
		parts := parseStringParts(t.StringValue, t.Quote, t.Interpolate)
		return &StringExpr{node: node{t.Pos}, Parts: parts}
	case QWords:
		p.next()
		var elems []Expr
		for _, w := range t.Words {
			elems = append(elems, &LiteralExpr{node: node{t.Pos}, Value: w})
		}
		return &ListExpr{node: node{t.Pos}, Elems: elems}
	case Var:
		p.next()
		return varFromToken(t)
	case LParen:
		p.next()
		if p.accept(RParen).Kind != EOF {
			return &ListExpr{node: node{t.Pos}}
		}
		elems := p.parseExprList(RParen)
		p.expect(RParen, ")")
		if len(elems) == 1 {
			return elems[0]
		}
		return &ListExpr{node: node{t.Pos}, Elems: elems}
	case LBracket:
		p.next()
		elems := p.parseExprList(RBracket)
		p.expect(RBracket, "]")
		return &ArrayExpr{node: node{t.Pos}, Elems: elems}
	case LBrace:
		p.next()
		var pairs []HashPair
		for p.err == nil && p.cur().Kind != RBrace && p.cur().Kind != EOF {
			key := p.parseExpr(0)
			p.expect(FatArrow, "=>")
			value := p.parseExpr(0)
			pairs = append(pairs, HashPair{Key: key, Value: value})
			if p.accept(Comma).Kind == EOF {
				break
			}
		}
		p.expect(RBrace, "}")
		return &HashExpr{node: node{t.Pos}, Pairs: pairs}
	case Ident:
		switch t.Text {
		case "STDOUT", "STDERR":
			p.next()
			return &HandleExpr{node: node{t.Pos}, Name: t.Text}
		case "my":
			p.next()
			if p.cur().Kind != LParen {
				p.fail(t.Pos, "my expression requires a parenthesized declaration")
				return nil
			}
			p.next()
			var decls []*VarExpr
			for p.err == nil && p.cur().Kind != RParen {
				decls = append(decls, p.parseVarToken())
				if p.accept(Comma).Kind == EOF {
					break
				}
			}
			p.expect(RParen, ")")
			p.expect(Assign, "=")
			value := p.parseExpr(0)
			return &MyExpr{node: node{t.Pos}, Decls: decls, Value: value, ListDecl: true}
		case "undef":
			p.next()
			return &LiteralExpr{node: node{t.Pos}, Value: nil}
		case "__PACKAGE__":
			p.next()
			return &CallExpr{node: node{t.Pos}, Name: "__PACKAGE__"}
		case "__FILE__":
			p.next()
			return &CallExpr{node: node{t.Pos}, Name: "__FILE__"}
		case "__LINE__":
			p.next()
			return &CallExpr{node: node{t.Pos}, Name: "__LINE__"}
		case "__SUB__":
			p.next()
			return &CallExpr{node: node{t.Pos}, Name: "__SUB__"}
		case "sub":
			p.next()
			if p.cur().Kind != LBrace {
				p.fail(t.Pos, "anonymous sub requires a block")
				return nil
			}
			body := p.parseBlock()
			return &AnonymousSubExpr{node: node{t.Pos}, Body: body}
		case "eval":
			p.next()
			if p.cur().Kind != LBrace {
				p.fail(t.Pos, "string eval is not supported")
				return nil
			}
			body := p.parseBlock()
			return &EvalExpr{node: node{t.Pos}, Body: body}
		case "do":
			p.next()
			if p.cur().Kind != LBrace {
				p.fail(t.Pos, "do requires a block")
				return nil
			}
			body := p.parseBlock()
			return &DoExpr{node: node{t.Pos}, Body: body}
		}
		if p.peek(1).Kind == FatArrow || p.peek(1).Kind == Arrow {
			p.next()
			return &LiteralExpr{node: node{t.Pos}, Value: t.Text}
		}
		if isBuiltin(t.Text) {
			p.next()
			return p.parseBuiltinCall(t.Pos, t.Text)
		}
		if p.peek(1).Kind == DoubleColon || strings.Contains(t.Text, "::") {
			name := t.Text
			if p.peek(1).Kind == DoubleColon {
				name = p.parseModuleName()
			} else {
				p.next()
			}
			if name == "" {
				p.fail(t.Pos, "expected name")
				return nil
			}
			if p.cur().Kind == FatArrow || p.cur().Kind == Arrow {
				return &LiteralExpr{node: node{t.Pos}, Value: name}
			}
			if p.accept(LParen).Kind != EOF {
				args := p.parseExprList(RParen)
				p.expect(RParen, ")")
				return &CallExpr{node: node{t.Pos}, Name: name, Args: args, Paren: true}
			}
			return &CallExpr{node: node{t.Pos}, Name: name}
		}
		if msg, ok := unsupportedBareword(t.Text); ok {
			p.fail(t.Pos, "%s", msg)
			return nil
		}
		if p.peek(1).Kind == FatArrow {
			p.next()
			return &LiteralExpr{node: node{t.Pos}, Value: t.Text}
		}
		if p.peek(1).Kind == Arrow {
			p.next()
			return &LiteralExpr{node: node{t.Pos}, Value: t.Text}
		}
		if p.peek(1).Kind == LParen {
			p.next()
			p.next()
			args := p.parseExprList(RParen)
			p.expect(RParen, ")")
			return &CallExpr{node: node{t.Pos}, Name: t.Text, Args: args, Paren: true}
		}
		p.fail(t.Pos, "unknown function or bareword %q", t.Text)
		return nil
	case EOF:
		p.fail(t.Pos, "expected expression")
		return nil
	default:
		if t.Kind == Star {
			p.fail(t.Pos, "typeglob is not supported")
			return nil
		}
		if t.Kind == Lt {
			if p.peek(1).Kind == Ident && p.peek(1).Text == "STDIN" && p.peek(2).Kind == Gt {
				p.next() // <
				p.next() // STDIN
				p.next() // >
				return &CallExpr{node: node{t.Pos}, Name: "readline", Args: []Expr{&HandleExpr{node: node{t.Pos}, Name: "STDIN"}}}
			}
			p.fail(t.Pos, "file I/O is not supported")
			return nil
		}
		p.fail(t.Pos, "expected expression, got %s", p.describe(t))
		return nil
	}
}

func parseNumber(text string) any {
	clean := strings.ReplaceAll(text, "_", "")
	base := 10
	digits := clean
	if len(clean) >= 2 && clean[0] == '0' {
		switch clean[1] {
		case 'x', 'X':
			base, digits = 16, clean[2:]
		case 'b', 'B':
			base, digits = 2, clean[2:]
		case 'o', 'O':
			base, digits = 8, clean[2:]
		default:
			if !strings.ContainsAny(clean, ".eE") {
				base, digits = 8, clean[1:]
			}
		}
	}
	if strings.ContainsAny(clean, ".eE") {
		if v, err := strconv.ParseFloat(clean, 64); err == nil {
			return v
		}
	}
	if v, err := strconv.ParseInt(digits, base, 64); err == nil {
		return v
	}
	if v, err := strconv.ParseUint(digits, base, 64); err == nil {
		return int64(v)
	}
	return int64(0)
}

func validateRegexFlags(op, flags string) string {
	allowed := "imsxg"
	if op == "s" {
		allowed = "egimsxr"
	}
	if op == "tr" || op == "y" {
		allowed = "cdsr"
	}
	for _, flag := range flags {
		if !strings.ContainsRune(allowed, flag) {
			return fmt.Sprintf("unsupported regex flag %q", flag)
		}
	}
	return ""
}

func isBuiltin(name string) bool {
	switch name {
	case "print", "say", "printf", "sprintf", "join", "split", "push", "pop", "shift", "unshift", "splice",
		"reverse", "sort", "map", "grep", "scalar", "defined", "undef", "ref", "length", "substr", "index", "rindex",
		"chomp", "chop", "lc", "uc", "lcfirst", "ucfirst", "chr", "ord", "hex", "oct", "quotemeta",
		"abs", "int", "sqrt", "sin", "cos", "atan2", "log", "exp", "rand", "srand", "time", "localtime", "gmtime", "keys", "values", "each", "exists",
		"delete", "die", "warn", "exit", "bless", "wantarray", "require", "readline":
		return true
	}
	return false
}

func (p *parser) parseBuiltinCall(pos Pos, name string) Expr {
	var block *BlockExpr
	if name == "sort" || name == "map" || name == "grep" {
		if p.cur().Kind == LBrace {
			body := p.parseBlock()
			block = &BlockExpr{node: node{pos}, Body: body}
		}
	}
	paren := p.accept(LParen).Kind != EOF
	var args []Expr
	if paren {
		args = p.parseExprList(RParen)
		p.expect(RParen, ")")
		return &CallExpr{node: node{pos}, Name: name, Args: args, Paren: true, Block: block}
	}
	if name == "wantarray" {
		return &CallExpr{node: node{pos}, Name: name}
	}
	if name == "require" && !paren {
		if p.cur().Kind == Ident && p.peek(1).Kind != LParen {
			mod := p.parseModuleName()
			if mod != "" {
				return &CallExpr{node: node{pos}, Name: name, Args: []Expr{&LiteralExpr{node: node{pos}, Value: mod}}}
			}
		}
	}
	if name == "undef" && (p.cur().Kind == Comma || p.cur().Kind == RParen || p.cur().Kind == RBrace || p.cur().Kind == Semicolon || p.cur().Kind == EOF) {
		return &CallExpr{node: node{pos}, Name: name}
	}
	if name == "print" || name == "say" || name == "printf" {
		if p.cur().Kind == Ident && (p.cur().Text == "STDOUT" || p.cur().Text == "STDERR") {
			t := p.next()
			args = append(args, &HandleExpr{node: node{t.Pos}, Name: t.Text})
		} else if p.cur().Kind == Ident && p.peek(1).Kind != LParen && p.peek(1).Kind != Comma && p.peek(1).Kind != Semicolon && p.peek(1).Kind != RParen && p.peek(1).Kind != RBrace && p.peek(1).Kind != EOF {
			// likely filehandle: print FH "..." - but not if followed by builtin-like keywords
			switch p.cur().Text {
			case "exists", "defined", "delete", "undef", "scalar", "keys", "values":
				// not a filehandle
			default:
				p.fail(p.cur().Pos, "file I/O is not supported")
				return nil
			}
		}
	}

	if isUnaryBuiltin(name) {
		if p.cur().Kind != Semicolon && p.cur().Kind != RParen && p.cur().Kind != RBrace && p.cur().Kind != EOF && !isModifier(p.cur()) {
			args = append(args, p.parseUnary())
		}
		return &CallExpr{node: node{pos}, Name: name, Args: args}
	}

	for p.err == nil && p.cur().Kind != Semicolon && p.cur().Kind != RParen && p.cur().Kind != RBracket && p.cur().Kind != RBrace && p.cur().Kind != EOF && !isModifier(p.cur()) {
		args = append(args, p.parseExpr(0))
		if p.accept(Comma).Kind == EOF {
			break
		}
	}
	return &CallExpr{node: node{pos}, Name: name, Args: args, Block: block}
}

func isUnaryBuiltin(name string) bool {
	switch name {
	case "scalar", "defined", "undef", "ref", "length", "lc", "uc", "lcfirst", "ucfirst", "chr", "ord", "hex", "oct",
		"quotemeta", "abs", "int", "sqrt", "sin", "cos", "log", "exp", "rand", "srand", "time", "localtime", "gmtime", "keys", "values", "each", "exists", "delete", "chomp", "chop", "readline":
		return true
	}
	return false
}

func isModifier(t Token) bool {
	return t.Kind == Ident && (t.Text == "if" || t.Text == "unless" || t.Text == "while" || t.Text == "until" || t.Text == "for" || t.Text == "foreach")
}

func parseStringParts(raw string, quote byte, interpolate bool) []StringPart {
	if !interpolate {
		return []StringPart{{Text: unescapeString(raw, quote)}}
	}
	var parts []StringPart
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			parts = append(parts, StringPart{Text: lit.String()})
			lit.Reset()
		}
	}
	for i := 0; i < len(raw); {
		if raw[i] == '\\' {
			text, n := unescapeOne(raw[i:], quote)
			lit.WriteString(text)
			i += n
			continue
		}
		if raw[i] == '$' || raw[i] == '@' {
			sigil := raw[i]
			j := i + 1
			name := ""
			deref := false
			if j < len(raw) && raw[j] == '{' {
				j++
				start := j
				for j < len(raw) && raw[j] != '}' {
					j++
				}
				name = raw[start:j]
				if j < len(raw) {
					j++
				}
			} else if j < len(raw) && raw[j] == '$' && j+1 < len(raw) && (raw[j+1] == '{' || isIdentStart(raw[j+1]) || (raw[j+1] >= '0' && raw[j+1] <= '9')) {
				deref = true
				j++ // inner $
				if j < len(raw) && raw[j] == '{' {
					j++
					start := j
					for j < len(raw) && raw[j] != '}' {
						j++
					}
					name = raw[start:j]
					if j < len(raw) {
						j++
					}
				} else if j < len(raw) && (raw[j] >= '0' && raw[j] <= '9') {
					start := j
					for j < len(raw) && (raw[j] >= '0' && raw[j] <= '9') {
						j++
					}
					name = raw[start:j]
				} else {
					start := j
					for j < len(raw) && isIdentPart(raw[j]) {
						j++
					}
					if j+1 < len(raw) && raw[j] == ':' && raw[j+1] == ':' {
						j += 2
						for j < len(raw) && isIdentPart(raw[j]) {
							j++
						}
					}
					name = raw[start:j]
				}
			} else {
				start := j
				if j < len(raw) && (raw[j] >= '0' && raw[j] <= '9') {
					for j < len(raw) && raw[j] >= '0' && raw[j] <= '9' {
						j++
					}
				} else if j < len(raw) && strings.ContainsRune("&'`+!?~", rune(raw[j])) {
					j++
				} else if j < len(raw) && sigil == '@' && (raw[j] == '-' || raw[j] == '+') {
					j++
				} else if j < len(raw) && sigil == '%' && raw[j] == '+' {
					j++
				} else if j < len(raw) && raw[j] == '#' && sigil == '$' && j+1 < len(raw) && isIdentStart(raw[j+1]) {
					j++ // '#'
					for j < len(raw) && isIdentPart(raw[j]) {
						j++
					}
				} else {
					for j < len(raw) && isIdentPart(raw[j]) {
						j++
					}
					if j+1 < len(raw) && raw[j] == ':' && raw[j+1] == ':' {
						j += 2
						for j < len(raw) && isIdentPart(raw[j]) {
							j++
						}
					}
				}
				name = raw[start:j]
			}
			if name != "" {
				flush()
				var expr Expr = &VarExpr{node: node{}, Sigil: sigil, Name: name, Deref: deref}
				if j < len(raw) && (raw[j] == '{' || raw[j] == '[') {
					open := raw[j]
					close := byte('}')
					if open == '[' {
						close = ']'
					}
					if key, end, ok := parseInterpolationKey(raw, j+1, close); ok {
						if open == '{' {
							expr = &HashIndexExpr{node: node{}, Base: expr, Key: key}
						} else if sigil == '@' {
							expr = &SliceExpr{node: node{}, Base: expr, Indices: []Expr{key}}
						} else {
							expr = &IndexExpr{node: node{}, Base: expr, Index: key}
						}
						j = end
					}
				}
				for j+2 < len(raw) && raw[j] == '-' && raw[j+1] == '>' && (raw[j+2] == '{' || raw[j+2] == '[') {
					open := raw[j+2]
					close := byte('}')
					if open == '[' {
						close = ']'
					}
					if key, end, ok := parseInterpolationKey(raw, j+3, close); ok {
						if open == '{' {
							expr = &HashIndexExpr{node: node{}, Base: expr, Key: key}
						} else if v, ok2 := expr.(*VarExpr); ok2 && v.Sigil == '@' {
							expr = &SliceExpr{node: node{}, Base: expr, Indices: []Expr{key}}
						} else {
							expr = &IndexExpr{node: node{}, Base: expr, Index: key}
						}
						j = end
						continue
					}
					break
				}
				parts = append(parts, StringPart{Expr: expr})
				i = j
				continue
			}
		}
		lit.WriteByte(raw[i])
		i++
	}
	flush()
	return parts
}

func parseInterpolationSimple(raw string, start int) (Expr, int, bool) {
	i := start
	if i >= len(raw) {
		return nil, start, false
	}
	if raw[i] == '$' {
		i++
		nameStart := i
		for i < len(raw) && isIdentPart(raw[i]) {
			i++
		}
		if nameStart == i {
			return nil, start, false
		}
		return &VarExpr{node: node{}, Sigil: '$', Name: raw[nameStart:i]}, i, true
	}
	if raw[i] == '\'' || raw[i] == '"' {
		quote := raw[i]
		i++
		var value strings.Builder
		for i < len(raw) && raw[i] != quote {
			if raw[i] == '\\' && i+1 < len(raw) {
				i++
			}
			value.WriteByte(raw[i])
			i++
		}
		if i >= len(raw) {
			return nil, start, false
		}
		i++
		return &LiteralExpr{node: node{}, Value: value.String()}, i, true
	}
	if (raw[i] >= '0' && raw[i] <= '9') || raw[i] == '-' {
		numStart := i
		if raw[i] == '-' {
			i++
		}
		for i < len(raw) && (raw[i] >= '0' && raw[i] <= '9' || (raw[i] == '.' && i+1 < len(raw) && raw[i+1] != '.')) {
			i++
		}
		if i == numStart || (raw[numStart] == '-' && i == numStart+1) {
			return nil, start, false
		}
		return &LiteralExpr{node: node{}, Value: parseNumber(raw[numStart:i])}, i, true
	}
	if isIdentStart(raw[i]) {
		nameStart := i
		for i < len(raw) && isIdentPart(raw[i]) {
			i++
		}
		return &LiteralExpr{node: node{}, Value: raw[nameStart:i]}, i, true
	}
	return nil, start, false
}

func parseInterpolationKey(raw string, start int, close byte) (Expr, int, bool) {
	i := start
	for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t') {
		i++
	}
	if i >= len(raw) {
		return nil, start, false
	}
	var expr Expr
	if raw[i] == '$' {
		i++
		nameStart := i
		for i < len(raw) && isIdentPart(raw[i]) {
			i++
		}
		if nameStart == i {
			return nil, start, false
		}
		expr = &VarExpr{node: node{}, Sigil: '$', Name: raw[nameStart:i]}
	} else if raw[i] == '\'' || raw[i] == '"' {
		quote := raw[i]
		i++
		var value strings.Builder
		for i < len(raw) && raw[i] != quote {
			if raw[i] == '\\' && i+1 < len(raw) {
				i++
			}
			value.WriteByte(raw[i])
			i++
		}
		if i >= len(raw) {
			return nil, start, false
		}
		i++
		expr = &LiteralExpr{node: node{}, Value: value.String()}
	} else if raw[i] >= '0' && raw[i] <= '9' || raw[i] == '-' {
		numStart := i
		if raw[i] == '-' {
			i++
		}
		for i < len(raw) && (raw[i] >= '0' && raw[i] <= '9' || (raw[i] == '.' && i+1 < len(raw) && raw[i+1] != '.')) {
			i++
		}
		expr = &LiteralExpr{node: node{}, Value: parseNumber(raw[numStart:i])}
	} else if isIdentStart(raw[i]) {
		nameStart := i
		for i < len(raw) && isIdentPart(raw[i]) {
			i++
		}
		expr = &LiteralExpr{node: node{}, Value: raw[nameStart:i]}
	} else {
		return nil, start, false
	}
	for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t') {
		i++
	}
	if i+1 < len(raw) && raw[i] == '.' && raw[i+1] == '.' {
		op := ".."
		j := i + 2
		if j < len(raw) && raw[j] == '.' {
			op = "..."
			j++
		}
		k := j
		for k < len(raw) && (raw[k] == ' ' || raw[k] == '\t') {
			k++
		}
		if right, end, ok := parseInterpolationSimple(raw, k); ok {
			expr = &RangeExpr{node: node{}, Left: expr, Right: right, Op: op}
			i = end
			for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t') {
				i++
			}
		}
	}
	if i >= len(raw) || raw[i] != close {
		return nil, start, false
	}
	return expr, i + 1, true
}

func unescapeString(raw string, quote byte) string {
	var out strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] != '\\' {
			out.WriteByte(raw[i])
			i++
			continue
		}
		text, n := unescapeOne(raw[i:], quote)
		out.WriteString(text)
		i += n
	}
	return out.String()
}

func unescapeOne(raw string, quote byte) (string, int) {
	if len(raw) < 2 {
		return "\\", 1
	}
	if quote == '\'' {
		if raw[1] == '\\' || raw[1] == '\'' {
			return string(raw[1]), 2
		}
		return raw[:2], 2
	}
	switch raw[1] {
	case 'n':
		return "\n", 2
	case 't':
		return "\t", 2
	case 'r':
		return "\r", 2
	case 'f':
		return "\f", 2
	case 'b':
		return "\b", 2
	case 'a':
		return "\a", 2
	case 'e':
		return "\x1b", 2
	case '\\':
		return "\\", 2
	case '"':
		return "\"", 2
	case '$':
		return "$", 2
	case '@':
		return "@", 2
	case '%':
		return "%", 2
	case 'x':
		if len(raw) >= 4 && raw[2] == '{' {
			if end := strings.IndexByte(raw, '}'); end >= 0 {
				if v, err := strconv.ParseUint(raw[3:end], 16, 32); err == nil {
					return string(rune(v)), end + 1
				}
			}
		}
		if len(raw) >= 4 {
			if v, err := strconv.ParseUint(raw[2:4], 16, 8); err == nil {
				return string(byte(v)), 4
			}
		}
		return "\\x", 2
	case 'c':
		if len(raw) >= 3 {
			return string(raw[2] ^ 0x40), 3
		}
	}
	return raw[:2], 2
}

func unsupportedBareword(name string) (string, bool) {
	switch name {
	case "local":
		return "local is not supported", true
	case "state":
		return "state is not supported", true
	case "tie", "untie", "tied":
		return "tie is not supported", true
	case "goto":
		return "goto is not supported", true
	case "caller":
		return "caller is not supported", true
	case "pack", "unpack":
		return "pack is not supported", true
	case "chdir":
		return "chdir is not supported", true
	case "system", "exec", "fork", "wait", "waitpid":
		return "system is not supported", true
	case "continue":
		return "continue block is not supported", true
	case "format":
		return "format is not supported", true
	case "given", "when", "default":
		return "given/when is not supported", true
	case "open", "close", "read", "write", "sysread", "syswrite", "opendir", "readdir", "closedir", "stat", "lstat":
		return "file I/O is not supported", true
	}
	return "", false
}
