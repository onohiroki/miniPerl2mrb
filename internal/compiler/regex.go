package compiler

import (
	"strconv"
	"strings"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

func isMatchVariable(v *syntax.VarExpr) bool {
	if v.Sigil == '$' {
		if len(v.Name) >= 1 && v.Name[0] >= '1' && v.Name[0] <= '9' {
			return true
		}
		switch v.Name {
		case "&", "`", "'", "+":
			return true
		}
	}
	if v.Sigil == '@' && (v.Name == "-" || v.Name == "+") {
		return true
	}
	return v.Sigil == '%' && v.Name == "+"
}

func (c *Compiler) compileMatchVariable(s *scope, v *syntax.VarExpr, ctx exprContext, dst int) {
	if v.Sigil == '@' {
		kind := s.alloc(1)
		c.compileStringLiteral(s, kind, v.Name)
		value := s.alloc(1)
		c.emitModuleCall(s, "match_offsets", []int{kind}, value)
		if ctx == contextScalar || ctx == contextVoid {
			count := s.alloc(1)
			c.emitModuleCall(s, "av_size", []int{value}, count)
			s.emitMove(dst, count)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '%' {
		c.emitNewHV(s, dst)
		return
	}
	method := "match_capture"
	var args []int
	if len(v.Name) >= 1 && v.Name[0] >= '1' && v.Name[0] <= '9' {
		index, _ := strconv.Atoi(v.Name)
		arg := s.alloc(1)
		c.compileInteger(s, arg, int64(index))
		args = []int{arg}
	} else {
		method = map[string]string{
			"&": "match_whole",
			"`": "match_pre",
			"'": "match_post",
			"+": "match_last",
		}[v.Name]
	}
	value := s.alloc(1)
	c.emitModuleCall(s, method, args, value)
	if ctx == contextList {
		c.emitModuleCall(s, "list_from_value", []int{value}, dst)
	} else {
		s.emitMove(dst, value)
	}
}

func (c *Compiler) compileRegexExpr(s *scope, e *syntax.RegexExpr, ctx exprContext, dst int) {
	pattern := s.alloc(1)
	c.compileRegexPattern(s, e, pattern)
	if e.Compiled {
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{pattern}, dst)
		} else {
			s.emitMove(dst, pattern)
		}
		return
	}
	cell := s.alloc(1)
	c.compileRegexTarget(s, nil, cell)
	global := strings.Contains(e.Flags, "g")
	c.compileMatch(s, cell, pattern, global, ctx, dst)
}

func (c *Compiler) compileRegexPattern(s *scope, e syntax.Expr, dst int) {
	if re, ok := e.(*syntax.RegexExpr); ok {
		pattern := s.alloc(1)
		flags := s.alloc(1)
		c.compileStringLiteral(s, pattern, re.Pattern)
		c.compileStringLiteral(s, flags, re.Flags)
		c.emitModuleCall(s, "regexp", []int{pattern, flags}, dst)
		return
	}
	value := s.alloc(1)
	c.compileExpr(s, e, contextScalar, value)
	c.emitModuleCall(s, "as_regex", []int{value}, dst)
}

func (c *Compiler) compileMatchBind(s *scope, e *syntax.BinaryExpr, ctx exprContext, dst int) {
	switch right := e.Right.(type) {
	case *syntax.SubstExpr:
		c.compileSubst(s, e.Left, right, dst)
		return
	case *syntax.TranslitExpr:
		c.compileTranslit(s, e.Left, right, dst)
		return
	}
	cell := s.alloc(1)
	c.compileRegexTarget(s, e.Left, cell)
	pattern := s.alloc(1)
	c.compileRegexPattern(s, e.Right, pattern)
	global := false
	if re, ok := e.Right.(*syntax.RegexExpr); ok {
		global = strings.Contains(re.Flags, "g")
	}
	c.compileMatch(s, cell, pattern, global, ctx, dst)
	if e.Op == "!~" {
		c.emitModuleCall(s, "not", []int{dst}, dst)
	}
}

func (c *Compiler) compileMatch(s *scope, cell, pattern int, global bool, ctx exprContext, dst int) {
	globalReg := s.alloc(1)
	if global {
		c.compileInteger(s, globalReg, 1)
	} else {
		c.compileInteger(s, globalReg, 0)
	}
	want := s.alloc(1)
	switch ctx {
	case contextVoid:
		c.compileInteger(s, want, 0)
	case contextList:
		c.compileInteger(s, want, 2)
	default:
		c.compileInteger(s, want, 1)
	}
	c.emitModuleCall(s, "match", []int{cell, pattern, globalReg, want}, dst)
}

func (c *Compiler) compileRegexTarget(s *scope, target syntax.Expr, dst int) {
	if target == nil {
		target = &syntax.VarExpr{Sigil: '$', Name: "_"}
	}
	switch n := target.(type) {
	case *syntax.VarExpr:
		if n.Sigil == '$' && n.Name == "0" && !n.Deref && n.Base == nil {
			value := s.alloc(1)
			s.emit(bytecode.OpGETGV, uint32(value), s.sym("$0"))
			c.emitNewCell(s, dst, value)
			return
		}
		if n.Sigil == '$' && n.Name == "$" && !n.Deref && n.Base == nil {
			value := s.alloc(1)
			c.emitModuleCall(s, "pid", nil, value)
			c.emitNewCell(s, dst, value)
			return
		}
		if n.Sigil == '$' {
			c.compileVarContainer(s, n, dst)
			return
		}
	case *syntax.IndexExpr:
		base, index := s.alloc(1), s.alloc(1)
		c.compileLValueArrayBase(s, n.Base, base)
		c.compileExpr(s, n.Index, contextScalar, index)
		c.emitModuleCall(s, "av_lcell", []int{base, index}, dst)
		return
	case *syntax.HashIndexExpr:
		base, key := s.alloc(1), s.alloc(1)
		c.compileLValueContainer(s, n.Base, '%', base)
		c.compileExpr(s, n.Key, contextScalar, key)
		c.emitModuleCall(s, "hv_lcell", []int{base, key}, dst)
		return
	}
	value := s.alloc(1)
	c.compileExpr(s, target, contextScalar, value)
	c.emitNewCell(s, dst, value)
}

func (c *Compiler) compileSubst(s *scope, target syntax.Expr, e *syntax.SubstExpr, dst int) {
	cell := s.alloc(1)
	c.compileRegexTarget(s, target, cell)
	pattern := s.alloc(1)
	c.compileRegexPattern(s, &syntax.RegexExpr{Pattern: e.Pattern, Flags: e.Flags}, pattern)
	global := s.alloc(1)
	if strings.Contains(e.Flags, "g") {
		c.compileInteger(s, global, 1)
	} else {
		c.compileInteger(s, global, 0)
	}
	rmode := s.alloc(1)
	if strings.Contains(e.Flags, "r") {
		c.compileInteger(s, rmode, 1)
	} else {
		c.compileInteger(s, rmode, 0)
	}
	if strings.Contains(e.Flags, "e") {
		expr, err := syntax.ParseExpr(e.Replacement)
		if err != nil {
			c.failNode(e, "invalid s///e replacement: %v", err)
			return
		}
		cb := s.alloc(1)
		anon := &syntax.AnonymousSubExpr{
			Body: []syntax.Stmt{
				&syntax.ReturnStmt{Value: expr},
			},
		}
		c.compileAnonymousSub(s, anon, cb)
		c.emitModuleCall(s, "subst_eval", []int{cell, pattern, cb, global, rmode}, dst)
		return
	}
	replacement := s.alloc(1)
	c.compileStringLiteral(s, replacement, e.Replacement)
	c.emitModuleCall(s, "subst", []int{cell, pattern, replacement, global, rmode}, dst)
}

func (c *Compiler) compileTranslit(s *scope, target syntax.Expr, e *syntax.TranslitExpr, dst int) {
	cell := s.alloc(1)
	c.compileRegexTarget(s, target, cell)
	search := s.alloc(1)
	replacement := s.alloc(1)
	flags := s.alloc(1)
	c.compileStringLiteral(s, search, e.Pattern)
	c.compileStringLiteral(s, replacement, e.Replacement)
	c.compileStringLiteral(s, flags, e.Flags)
	c.emitModuleCall(s, "translit", []int{cell, search, replacement, flags}, dst)
}

func (c *Compiler) compileSplit(s *scope, e *syntax.CallExpr, ctx exprContext, dst int) {
	if len(e.Args) < 1 || len(e.Args) > 3 {
		c.failNode(e, "split expects a pattern, value, and optional limit")
		return
	}
	pattern := s.alloc(1)
	if _, ok := e.Args[0].(*syntax.RegexExpr); ok {
		c.compileRegexPattern(s, e.Args[0], pattern)
	} else {
		c.compileExpr(s, e.Args[0], contextScalar, pattern)
	}
	value := s.alloc(1)
	if len(e.Args) >= 2 {
		c.compileExpr(s, e.Args[1], contextScalar, value)
	} else {
		c.compileVar(s, &syntax.VarExpr{Sigil: '$', Name: "_"}, contextScalar, value)
	}
	limit := s.alloc(1)
	if len(e.Args) >= 3 {
		c.compileExpr(s, e.Args[2], contextScalar, limit)
	} else {
		c.compileInteger(s, limit, 0)
	}
	list := s.alloc(1)
	c.emitModuleCall(s, "split", []int{pattern, value, limit}, list)
	if ctx == contextScalar || ctx == contextVoid {
		count := s.alloc(1)
		c.emitModuleCall(s, "av_size", []int{list}, count)
		s.emitMove(dst, count)
	} else {
		s.emitMove(dst, list)
	}
}

func (c *Compiler) compileRange(s *scope, e *syntax.RangeExpr, ctx exprContext, dst int) {
	if ctx == contextList || ctx == contextVoid {
		left, right := s.alloc(1), s.alloc(1)
		c.compileExpr(s, e.Left, contextScalar, left)
		c.compileExpr(s, e.Right, contextScalar, right)
		c.emitModuleCall(s, "range", []int{left, right}, dst)
		return
	}
	id := c.nextRangeID
	c.nextRangeID++
	idReg := s.alloc(1)
	c.compileInteger(s, idReg, id)
	active := s.alloc(1)
	c.emitModuleCall(s, "flipflop_active", []int{idReg}, active)
	truth := s.alloc(1)
	c.emitTruthy(s, active, truth)
	startLabel := s.asm.newLabel()
	endLabel := s.asm.newLabel()
	s.asm.jmpIf(bytecode.OpJMPNOT, truth, startLabel)
	right := s.alloc(1)
	c.compileExpr(s, e.Right, contextScalar, right)
	c.emitModuleCall(s, "flipflop_finish", []int{idReg, right}, dst)
	s.asm.jmp(endLabel)
	s.asm.bind(startLabel)
	left := s.alloc(1)
	c.compileExpr(s, e.Left, contextScalar, left)
	if e.Op == ".." {
		right := s.alloc(1)
		c.compileExpr(s, e.Right, contextScalar, right)
		c.emitModuleCall(s, "flipflop_dot", []int{idReg, right}, dst)
	} else {
		c.emitModuleCall(s, "flipflop_start", []int{idReg, left}, dst)
	}
	s.asm.bind(endLabel)
}
