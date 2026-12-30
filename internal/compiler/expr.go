package compiler

import (
	"path/filepath"
	"strings"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

type exprContext int

const (
	contextScalar exprContext = iota
	contextList
	contextVoid
)

func (c *Compiler) compileExpr(s *scope, e syntax.Expr, ctx exprContext, dst int) {
	if c.err != nil || e == nil {
		return
	}
	sp0 := s.sp
	if dst < 0 {
		dst = s.alloc(1)
	}
	defer func() {
		if s.nlocals > sp0 {
			s.sp = s.nlocals
		} else {
			s.sp = sp0
		}
	}()
	wrap := needsScalarWrap(e)
	if call, ok := e.(*syntax.CallExpr); ok {
		if _, isSub := c.resolveSub(s, call.Name); isSub {
			wrap = false
		}
		if call.Name == "localtime" || call.Name == "gmtime" {
			wrap = false
		}
	}
	if ctx == contextList && wrap {
		value := s.alloc(1)
		c.compileExpr(s, e, contextScalar, value)
		c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		return
	}
	s.markLine(e.Pos())

	switch n := e.(type) {
	case *syntax.LiteralExpr:
		c.compileLiteral(s, n.Value, dst)
	case *syntax.HandleExpr:
		c.failNode(n, "file handle %s is only valid with print/say/printf", n.Name)
	case *syntax.StringExpr:
		c.compileString(s, n, dst)
	case *syntax.VarExpr:
		c.compileVar(s, n, ctx, dst)
	case *syntax.ListExpr:
		c.compileListExpr(s, n, ctx, dst)
	case *syntax.ArrayExpr:
		c.compileArrayExpr(s, n, ctx, dst)
	case *syntax.HashExpr:
		c.compileHashExpr(s, n, ctx, dst)
	case *syntax.PairExpr:
		c.compilePair(s, n, ctx, dst)
	case *syntax.UnaryExpr:
		c.compileUnary(s, n, dst)
	case *syntax.BinaryExpr:
		c.compileBinary(s, n, ctx, dst)
	case *syntax.TernaryExpr:
		c.compileTernary(s, n, ctx, dst)
	case *syntax.AssignExpr:
		c.compileAssign(s, n, ctx, dst)
	case *syntax.IncExpr:
		c.compileInc(s, n, dst)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{dst}, dst)
		}
	case *syntax.RefExpr:
		c.compileRef(s, n, dst)
	case *syntax.IndexExpr:
		value := s.alloc(1)
		c.compileIndex(s, n, value)
		c.finishScalarOrList(s, value, ctx, dst)
	case *syntax.HashIndexExpr:
		value := s.alloc(1)
		c.compileHashIndex(s, n, value)
		c.finishScalarOrList(s, value, ctx, dst)
	case *syntax.SliceExpr:
		c.compileSlice(s, n, ctx, dst)
	case *syntax.CallExpr:
		c.compileCall(s, n, ctx, dst)
	case *syntax.MyExpr:
		c.compileMyExpr(s, n, ctx, dst)
	case *syntax.AnonymousSubExpr:
		c.compileAnonymousSub(s, n, dst)
	case *syntax.EvalExpr:
		c.compileEval(s, n, ctx, dst)
	case *syntax.DoExpr:
		c.compileDoExpr(s, n, ctx, dst)
	case *syntax.MethodCallExpr:
		if n.Name == "" {
			c.compileCodeRefCall(s, n, ctx, dst)
		} else {
			c.compileMethodCall(s, n, ctx, dst)
		}
	case *syntax.RangeExpr:
		c.compileRange(s, n, ctx, dst)
	case *syntax.RegexExpr:
		c.compileRegexExpr(s, n, ctx, dst)
	case *syntax.SubstExpr:
		c.compileSubst(s, nil, n, dst)
	case *syntax.TranslitExpr:
		c.compileTranslit(s, nil, n, dst)
	default:
		c.failNode(n, "unsupported expression %T", e)
	}
}

func needsScalarWrap(e syntax.Expr) bool {
	switch n := e.(type) {
	case *syntax.LiteralExpr, *syntax.StringExpr, *syntax.UnaryExpr,
		*syntax.IncExpr, *syntax.RefExpr, *syntax.IndexExpr, *syntax.HashIndexExpr, *syntax.AnonymousSubExpr,
		*syntax.SubstExpr, *syntax.TranslitExpr:
		return true
	case *syntax.BinaryExpr:
		return n.Op != "=~" && n.Op != "!~"
	case *syntax.RegexExpr:
		return n.Compiled
	case *syntax.CallExpr:
		switch n.Name {
		case "keys", "values", "each", "split", "sort", "map", "grep", "reverse":
			return false
		default:
			return true
		}
	}
	return false
}

func (c *Compiler) finishScalarOrList(s *scope, value int, ctx exprContext, dst int) {
	if ctx == contextList {
		c.emitModuleCall(s, "list_from_value", []int{value}, dst)
	} else {
		s.emitMove(dst, value)
	}
}

func (c *Compiler) compileLiteral(s *scope, value any, dst int) {
	switch v := value.(type) {
	case nil:
		s.emit(bytecode.OpLOADNIL, uint32(dst))
	case int64:
		c.compileInteger(s, dst, v)
	case float64:
		c.compileFloat(s, dst, v)
	case string:
		c.compileStringLiteral(s, dst, v)
	default:
		c.fail(syntax.Pos{}, "unsupported literal %T", value)
	}
}

func (c *Compiler) compileString(s *scope, e *syntax.StringExpr, dst int) {
	if len(e.Parts) == 0 {
		c.compileStringLiteral(s, dst, "")
		return
	}
	first := s.alloc(1)
	part := e.Parts[0]
	if part.Expr == nil {
		c.compileStringLiteral(s, first, part.Text)
	} else {
		c.compileInterpolated(s, part.Expr, first)
	}
	result := first
	for _, p := range e.Parts[1:] {
		next := s.alloc(1)
		if p.Expr == nil {
			c.compileStringLiteral(s, next, p.Text)
		} else {
			c.compileInterpolated(s, p.Expr, next)
		}
		joined := s.alloc(1)
		c.emitModuleCall(s, "concat", []int{result, next}, joined)
		result = joined
	}
	s.emitMove(dst, result)
}

func (c *Compiler) compileInterpolated(s *scope, e syntax.Expr, dst int) {
	if v, ok := e.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') {
		value := s.alloc(1)
		c.compileVarContainer(s, v, value)
		c.emitModuleCall(s, "interp_container", []int{value}, dst)
		return
	}
	if sl, ok := e.(*syntax.SliceExpr); ok {
		if v, ok := sl.Base.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') {
			value := s.alloc(1)
			c.compileSlice(s, sl, contextList, value)
			c.emitModuleCall(s, "interp_container", []int{value}, dst)
			return
		}
	}
	c.compileExpr(s, e, contextScalar, dst)
}

func (c *Compiler) compileVar(s *scope, v *syntax.VarExpr, ctx exprContext, dst int) {
	if v.Package != "" {
		key := s.key(v)
		if _, ok := c.fileGlobals[key]; !ok {
			c.fileGlobals[key] = globalName(key)
		}
		c.compileGlobalVar(s, v, ctx, dst)
		return
	}
	if v.Sigil == '$' && v.Name == "0" {
		value := s.alloc(1)
		s.emit(bytecode.OpGETGV, uint32(value), s.sym("$0"))
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '$' && v.Name == "$" {
		value := s.alloc(1)
		c.emitModuleCall(s, "pid", nil, value)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '$' && v.Name == "?" {
		value := s.alloc(1)
		c.compileInteger(s, value, 0)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '$' && v.Name == "." {
		value := s.alloc(1)
		c.compileInteger(s, value, 0)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '$' && v.Name == "!" {
		value := s.alloc(1)
		c.emitModuleCall(s, "os_error", nil, value)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '$' && v.Name == "^O" {
		value := s.alloc(1)
		c.emitModuleCall(s, "os_name", nil, value)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '$' && v.Name == "^X" {
		value := s.alloc(1)
		s.emit(bytecode.OpGETGV, uint32(value), s.sym("$0"))
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if v.Sigil == '$' && v.Name == "@" {
		value := s.alloc(1)
		c.emitModuleCall(s, "get_err", nil, value)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{value}, dst)
		} else {
			s.emitMove(dst, value)
		}
		return
	}
	if isMatchVariable(v) {
		c.compileMatchVariable(s, v, ctx, dst)
		return
	}
	if v.Sigil == '$' && strings.HasPrefix(v.Name, "#") {
		name := strings.TrimPrefix(v.Name, "#")
		av := &syntax.VarExpr{Sigil: '@', Name: name}
		value := s.alloc(1)
		c.compileVarContainer(s, av, value)
		c.emitModuleCall(s, "as_av", []int{value}, value)
		last := s.alloc(1)
		c.emitModuleCall(s, "av_last", []int{value}, last)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{last}, dst)
		} else {
			s.emitMove(dst, last)
		}
		return
	}
	if v.Deref || v.Base != nil {
		value := s.alloc(1)
		c.compileDerefVar(s, v, value)
		if v.Sigil == '$' {
			if ctx == contextList {
				c.emitModuleCall(s, "list_from_cell", []int{value}, dst)
			} else {
				c.emitModuleCall(s, "cell_get", []int{value}, dst)
			}
		} else if v.Sigil == '@' {
			if ctx == contextList {
				s.emitMove(dst, value)
			} else {
				c.emitModuleCall(s, "av_size", []int{value}, dst)
			}
		} else if v.Sigil == '%' {
			if ctx == contextList {
				c.emitModuleCall(s, "hv_pairs", []int{value}, dst)
			} else {
				c.emitModuleCall(s, "hv_size", []int{value}, dst)
			}
		}
		return
	}

	slot, level, ok := s.lookupLocalLevel(s.key(v))
	if !ok {
		if _, global := c.fileGlobals[s.key(v)]; global {
			c.compileGlobalVar(s, v, ctx, dst)
			return
		}
		c.failNode(v, "undeclared variable %s", v.String())
		return
	}
	value := slot
	if level >= 0 {
		value = s.alloc(1)
		s.emit(bytecode.OpGETUPVAR, uint32(value), uint32(slot), uint32(level))
	}
	switch v.Sigil {
	case '$':
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_cell", []int{value}, dst)
		} else {
			c.emitMethodCall(s, value, "get", nil, dst)
		}
	case '@':
		if ctx == contextList {
			s.emitMove(dst, value)
		} else {
			c.emitModuleCall(s, "av_size", []int{value}, dst)
		}
	case '%':
		if ctx == contextList {
			c.emitModuleCall(s, "hv_pairs", []int{value}, dst)
		} else {
			c.emitModuleCall(s, "hv_size", []int{value}, dst)
		}
	default:
		c.failNode(v, "unsupported variable sigil %q", v.Sigil)
	}
}

func (c *Compiler) compileDerefVar(s *scope, v *syntax.VarExpr, dst int) {
	value := s.alloc(1)
	if v.Base != nil {
		c.compileExpr(s, v.Base, contextScalar, value)
	} else {
		ref := &syntax.VarExpr{Sigil: '$', Name: v.Name, Package: v.Package}
		c.compileVar(s, ref, contextScalar, value)
	}
	switch v.Sigil {
	case '$':
		c.emitModuleCall(s, "as_cell", []int{value}, dst)
	case '@':
		c.emitModuleCall(s, "as_av", []int{value}, dst)
	case '%':
		c.emitModuleCall(s, "as_hv", []int{value}, dst)
	}
}

func (c *Compiler) compileTargetContainer(s *scope, v *syntax.VarExpr, dst int) {
	if v.Deref || v.Base != nil {
		c.compileLValueContainer(s, v, v.Sigil, dst)
		return
	}
	c.compileVarContainer(s, v, dst)
}

func (c *Compiler) compileVarContainer(s *scope, v *syntax.VarExpr, dst int) {
	if v.Sigil == '$' && v.Name == "@" && !v.Deref && v.Base == nil && v.Package == "" {
		c.emitModuleCall(s, "err_cell", nil, dst)
		return
	}
	if isMatchVariable(v) && !v.Deref && v.Base == nil && v.Package == "" {
		value := s.alloc(1)
		c.compileMatchVariable(s, v, contextScalar, value)
		c.emitNewCell(s, dst, value)
		return
	}
	if v.Deref || v.Base != nil {
		c.compileDerefVar(s, v, dst)
		return
	}
	slot, level, ok := s.lookupLocalLevel(s.key(v))
	if !ok {
		if _, global := c.fileGlobals[s.key(v)]; global {
			c.ensureGlobal(s, v, dst)
			return
		}
		if v.Package != "" {
			key := s.key(v)
			c.fileGlobals[key] = globalName(key)
			c.ensureGlobal(s, v, dst)
			return
		}
		c.failNode(v, "undeclared variable %s", v.String())
		return
	}
	if level >= 0 {
		s.emit(bytecode.OpGETUPVAR, uint32(dst), uint32(slot), uint32(level))
	} else {
		s.emitMove(dst, slot)
	}
}

func (c *Compiler) compileListExpr(s *scope, e *syntax.ListExpr, ctx exprContext, dst int) {
	av := s.alloc(1)
	c.emitNewAV(s, av)
	c.compileListInto(s, av, e.Elems)
	if ctx == contextScalar {
		c.emitModuleCall(s, "list_scalar", []int{av}, dst)
	} else {
		s.emitMove(dst, av)
	}
}

func (c *Compiler) compileArrayExpr(s *scope, e *syntax.ArrayExpr, ctx exprContext, dst int) {
	av := s.alloc(1)
	c.emitNewAV(s, av)
	c.compileListInto(s, av, e.Elems)
	if ctx == contextList {
		c.emitModuleCall(s, "list_from_value", []int{av}, dst)
	} else {
		s.emitMove(dst, av)
	}
}

func (c *Compiler) compileHashExpr(s *scope, e *syntax.HashExpr, ctx exprContext, dst int) {
	hv := s.alloc(1)
	c.emitNewHV(s, hv)
	for _, pair := range e.Pairs {
		key, value := s.alloc(1), s.alloc(1)
		c.compileExpr(s, pair.Key, contextScalar, key)
		c.compileExpr(s, pair.Value, contextScalar, value)
		c.emitModuleCall(s, "hv_set", []int{hv, key, value}, hv)
	}
	if ctx == contextList {
		c.emitModuleCall(s, "list_from_value", []int{hv}, dst)
	} else {
		s.emitMove(dst, hv)
	}
}

func (c *Compiler) compilePair(s *scope, e *syntax.PairExpr, ctx exprContext, dst int) {
	if ctx == contextScalar {
		c.compileExpr(s, e.Value, contextScalar, dst)
		return
	}
	av := s.alloc(1)
	c.emitNewAV(s, av)
	key, value := s.alloc(1), s.alloc(1)
	c.compileExpr(s, e.Key, contextScalar, key)
	c.compileExpr(s, e.Value, contextScalar, value)
	c.emitModuleCall(s, "av_push_value", []int{av, key}, av)
	c.emitModuleCall(s, "av_push_value", []int{av, value}, av)
	s.emitMove(dst, av)
}

func (c *Compiler) compileListInto(s *scope, av int, elems []syntax.Expr) {
	for _, elem := range elems {
		if isListExpr(elem) {
			part := s.alloc(1)
			c.compileExpr(s, elem, contextList, part)
			c.emitModuleCall(s, "av_concat", []int{av, part}, av)
			continue
		}
		value := s.alloc(1)
		c.compileExpr(s, elem, contextScalar, value)
		c.emitModuleCall(s, "av_push_value", []int{av, value}, av)
	}
}

func isListExpr(e syntax.Expr) bool {
	switch n := e.(type) {
	case *syntax.ListExpr, *syntax.PairExpr, *syntax.SliceExpr:
		return true
	case *syntax.VarExpr:
		return n.Sigil == '@' || n.Sigil == '%'
	case *syntax.CallExpr:
		switch n.Name {
		case "sort", "map", "grep", "reverse", "keys", "values", "each", "split":
			return true
		}
	case *syntax.BinaryExpr:
		return n.Op == "=~" || n.Op == "!~"
	case *syntax.RegexExpr:
		return !n.Compiled
	}
	return false
}

func (c *Compiler) compileUnary(s *scope, e *syntax.UnaryExpr, dst int) {
	value := s.alloc(1)
	c.compileExpr(s, e.X, contextScalar, value)
	switch e.Op {
	case "!", "not":
		c.emitModuleCall(s, "not", []int{value}, dst)
	case "+":
		c.emitModuleCall(s, "num", []int{value}, dst)
	case "-":
		zero := s.alloc(1)
		c.compileInteger(s, zero, 0)
		c.emitModuleCall(s, "sub", []int{zero, value}, dst)
	case "~":
		c.emitModuleCall(s, "binvert", []int{value}, dst)
	case "lastidx":
		c.emitModuleCall(s, "av_last", []int{value}, dst)
	default:
		c.failNode(e, "unsupported unary operator %s", e.Op)
	}
}

func (c *Compiler) compileBinary(s *scope, e *syntax.BinaryExpr, ctx exprContext, dst int) {
	switch e.Op {
	case "&&", "and", "||", "or", "//":
		c.compileShortCircuit(s, e, dst)
		return
	case "=~", "!~":
		c.compileMatchBind(s, e, ctx, dst)
		return
	}
	left, right := s.alloc(1), s.alloc(1)
	c.compileExpr(s, e.Left, contextScalar, left)
	c.compileExpr(s, e.Right, contextScalar, right)
	method := map[string]string{
		"+": "add", "-": "sub", "*": "mul", "/": "div", "%": "mod", "**": "pow",
		".": "concat", "x": "repeat", "<<": "lshift", ">>": "rshift", "&": "band", "|": "bor", "^": "bxor",
		"==": "eq_num", "!=": "ne_num", "<": "lt_num", "<=": "le_num", ">": "gt_num", ">=": "ge_num", "<=>": "cmp_num",
		"eq": "eq_str", "ne": "ne_str", "lt": "lt_str", "le": "le_str", "gt": "gt_str", "ge": "ge_str", "cmp": "cmp_str",
		"xor": "xor",
	}[e.Op]
	if method == "" {
		c.failNode(e, "unsupported binary operator %s", e.Op)
		return
	}
	c.emitModuleCall(s, method, []int{left, right}, dst)
}

func (c *Compiler) compileShortCircuit(s *scope, e *syntax.BinaryExpr, dst int) {
	left := s.alloc(1)
	c.compileExpr(s, e.Left, contextScalar, left)
	elseLabel := s.asm.newLabel()
	endLabel := s.asm.newLabel()
	if e.Op == "//" {
		s.asm.jmpIf(bytecode.OpJMPNIL, left, elseLabel)
		s.emitMove(dst, left)
		s.asm.jmp(endLabel)
		s.asm.bind(elseLabel)
		c.compileExpr(s, e.Right, contextScalar, dst)
		s.asm.bind(endLabel)
		return
	}
	truth := s.alloc(1)
	c.emitTruthy(s, left, truth)
	if e.Op == "&&" || e.Op == "and" {
		s.asm.jmpIf(bytecode.OpJMPIF, truth, elseLabel)
		s.emitMove(dst, left)
		s.asm.jmp(endLabel)
	} else {
		s.emitMove(dst, left)
		s.asm.jmpIf(bytecode.OpJMPIF, truth, endLabel)
	}
	s.asm.bind(elseLabel)
	c.compileExpr(s, e.Right, contextScalar, dst)
	s.asm.bind(endLabel)
}

func (c *Compiler) compileTernary(s *scope, e *syntax.TernaryExpr, ctx exprContext, dst int) {
	truth := s.alloc(1)
	c.emitCondition(s, e.Cond, truth)
	elseLabel := s.asm.newLabel()
	endLabel := s.asm.newLabel()
	s.asm.jmpIf(bytecode.OpJMPNOT, truth, elseLabel)
	c.compileExpr(s, e.Yes, ctx, dst)
	s.asm.jmp(endLabel)
	s.asm.bind(elseLabel)
	c.compileExpr(s, e.No, ctx, dst)
	s.asm.bind(endLabel)
}

func (c *Compiler) compileAssign(s *scope, e *syntax.AssignExpr, ctx exprContext, dst int) {
	if e.Op != "=" {
		c.compileCompoundAssign(s, e, dst)
		if ctx == contextList {
			c.emitModuleCall(s, "list_from_value", []int{dst}, dst)
		}
		return
	}
	if len(e.Targets) == 0 {
		c.failNode(e, "assignment has no target")
		return
	}
	if len(e.Targets) > 1 || isContainerTarget(e.Targets[0]) {
		list := s.alloc(1)
		c.compileExpr(s, e.Value, contextList, list)
		c.assignList(s, e.Targets, list, ctx, dst)
		return
	}
	value := s.alloc(1)
	c.compileExpr(s, e.Value, contextScalar, value)
	c.compileLValueWrite(s, e.Targets[0], value)
	if ctx == contextList {
		c.emitModuleCall(s, "list_from_value", []int{value}, dst)
	} else {
		s.emitMove(dst, value)
	}
}

func isContainerTarget(e syntax.Expr) bool {
	switch v := e.(type) {
	case *syntax.VarExpr:
		return v.Sigil == '@' || v.Sigil == '%'
	case *syntax.SliceExpr:
		return true
	}
	return false
}

func (c *Compiler) assignList(s *scope, targets []syntax.Expr, list int, ctx exprContext, dst int) {
	if len(targets) == 1 {
		switch t := targets[0].(type) {
		case *syntax.VarExpr:
			if t.Sigil == '@' {
				if t.Name == "ISA" && t.Package != "" {
					pkg := s.alloc(1)
					c.compileStringLiteral(s, pkg, t.Package)
					c.emitModuleCall(s, "set_isa", []int{pkg, list}, list)
				}
				av := s.alloc(1)
				c.compileTargetContainer(s, t, av)
				c.emitModuleCall(s, "av_replace_values", []int{av, list}, av)
				if ctx == contextList {
					s.emitMove(dst, list)
				} else {
					c.emitModuleCall(s, "list_scalar", []int{list}, dst)
				}
				return
			}
			if t.Sigil == '%' {
				hv := s.alloc(1)
				c.compileTargetContainer(s, t, hv)
				c.emitModuleCall(s, "hv_replace_pairs", []int{hv, list}, hv)
				if ctx == contextList {
					s.emitMove(dst, list)
				} else {
					c.emitModuleCall(s, "list_scalar", []int{list}, dst)
				}
				return
			}
		case *syntax.SliceExpr:
			c.compileSliceWrite(s, t, list)
			if ctx == contextList {
				s.emitMove(dst, list)
			} else {
				c.emitModuleCall(s, "list_scalar", []int{list}, dst)
			}
			return
		}
	}
	for i, target := range targets {
		if v, ok := target.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') {
			if i != len(targets)-1 {
				c.failNode(target, "slurpy %s must be the last target", v.String())
				return
			}
			rest := s.alloc(1)
			index := s.alloc(1)
			c.compileInteger(s, index, int64(i))
			c.emitModuleCall(s, "av_tail", []int{list, index}, rest)
			container := s.alloc(1)
			c.compileVarContainer(s, v, container)
			if v.Sigil == '@' {
				c.emitModuleCall(s, "av_replace_values", []int{container, rest}, container)
			} else {
				c.emitModuleCall(s, "hv_replace_pairs", []int{container, rest}, container)
			}
			continue
		}
		value := s.alloc(1)
		index := s.alloc(1)
		c.compileInteger(s, index, int64(i))
		c.emitModuleCall(s, "av_get", []int{list, index}, value)
		c.compileLValueWrite(s, target, value)
	}
	if ctx == contextList {
		s.emitMove(dst, list)
	} else {
		c.emitModuleCall(s, "list_scalar", []int{list}, dst)
	}
}

func compoundAssignMethod(op string) string {
	switch op {
	case "+=":
		return "add_assign"
	case "-=":
		return "sub_assign"
	case "*=":
		return "mul_assign"
	case "/=":
		return "div_assign"
	case "%=":
		return "mod_assign"
	case "**=":
		return "pow_assign"
	case ".=":
		return "concat_assign"
	case "<<=":
		return "lshift_assign"
	case ">>=":
		return "rshift_assign"
	case "&=":
		return "band_assign"
	case "|=":
		return "bor_assign"
	case "^=":
		return "bxor_assign"
	}
	return ""
}

func (c *Compiler) compileCompoundAssign(s *scope, e *syntax.AssignExpr, dst int) {
	if len(e.Targets) != 1 {
		c.failNode(e, "compound assignment requires one target")
		return
	}
	if method := compoundAssignMethod(e.Op); method != "" {
		if cell, ok := c.simpleCellTarget(s, e.Targets[0]); ok {
			right := s.alloc(1)
			c.compileExpr(s, e.Value, contextScalar, right)
			c.emitMethodCall(s, cell, method, []int{right}, dst)
			return
		}
	}
	old := s.alloc(1)
	c.compileLValueRead(s, e.Targets[0], old)
	if e.Op == "&&=" || e.Op == "||=" || e.Op == "//=" {
		test := s.alloc(1)
		if e.Op == "//=" {
			defined := s.alloc(1)
			c.emitModuleCall(s, "defined", []int{old}, defined)
			c.emitTruthy(s, defined, test)
		} else {
			c.emitTruthy(s, old, test)
		}
		elseLabel := s.asm.newLabel()
		endLabel := s.asm.newLabel()
		keep := e.Op == "||=" || e.Op == "//="
		if keep {
			s.asm.jmpIf(bytecode.OpJMPIF, test, elseLabel)
		} else {
			s.asm.jmpIf(bytecode.OpJMPNOT, test, elseLabel)
		}
		value := s.alloc(1)
		c.compileExpr(s, e.Value, contextScalar, value)
		c.compileLValueWrite(s, e.Targets[0], value)
		s.emitMove(dst, value)
		s.asm.jmp(endLabel)
		s.asm.bind(elseLabel)
		s.emitMove(dst, old)
		s.asm.bind(endLabel)
		return
	}
	right := s.alloc(1)
	c.compileExpr(s, e.Value, contextScalar, right)
	op := strings.TrimSuffix(e.Op, "=")
	value := s.alloc(1)
	method := map[string]string{
		"+": "add", "-": "sub", "*": "mul", "/": "div", "%": "mod", "**": "pow",
		".": "concat", "x": "repeat", "<<": "lshift", ">>": "rshift", "&": "band", "|": "bor", "^": "bxor",
	}[op]
	if method == "" {
		c.failNode(e, "unsupported compound assignment %s", e.Op)
		return
	}
	c.emitModuleCall(s, method, []int{old, right}, value)
	c.compileLValueWrite(s, e.Targets[0], value)
	s.emitMove(dst, value)
}

func (c *Compiler) compileInc(s *scope, e *syntax.IncExpr, dst int) {
	if cell, ok := c.simpleCellTarget(s, e.Target); ok {
		method := "post_inc"
		if e.Op == "--" {
			if e.Prefix {
				method = "pre_dec"
			} else {
				method = "post_dec"
			}
		} else if e.Prefix {
			method = "pre_inc"
		}
		c.emitMethodCall(s, cell, method, nil, dst)
		return
	}
	old := s.alloc(1)
	c.compileLValueRead(s, e.Target, old)
	one := s.alloc(1)
	c.compileInteger(s, one, 1)
	value := s.alloc(1)
	method := "add"
	if e.Op == "--" {
		method = "sub"
	}
	c.emitModuleCall(s, method, []int{old, one}, value)
	c.compileLValueWrite(s, e.Target, value)
	if e.Prefix {
		s.emitMove(dst, value)
	} else {
		s.emitMove(dst, old)
	}
}

func (c *Compiler) compileRef(s *scope, e *syntax.RefExpr, dst int) {
	if v, ok := e.X.(*syntax.VarExpr); ok {
		if v.Sigil == '&' {
			name := v.Name
			if v.Package != "" {
				name = v.Package + "::" + name
			}
			full, found := c.resolveSub(s, name)
			if !found {
				c.failNode(v, "unknown subroutine %s", name)
				return
			}
			method := s.alloc(1)
			c.compileStringLiteral(s, method, subMethodName(full))
			c.emitModuleCall(s, "named_sub", []int{method}, dst)
			return
		}
		if v.Sigil == '$' && !v.Deref && v.Base == nil {
			if slot, level, found := s.lookupLocalLevel(s.key(v)); found {
				if level >= 0 {
					s.emit(bytecode.OpGETUPVAR, uint32(dst), uint32(slot), uint32(level))
				} else {
					s.emitMove(dst, slot)
				}
				return
			}
			if _, global := c.fileGlobals[s.key(v)]; global {
				c.ensureGlobal(s, v, dst)
				return
			}
		}
		if (v.Sigil == '@' || v.Sigil == '%') && !v.Deref && v.Base == nil {
			value := s.alloc(1)
			c.compileVarContainer(s, v, value)
			s.emitMove(dst, value)
			return
		}
	}
	value := s.alloc(1)
	c.compileExpr(s, e.X, contextScalar, value)
	c.emitModuleCall(s, "new_cell", []int{value}, dst)
}

func (c *Compiler) compileIndex(s *scope, e *syntax.IndexExpr, dst int) {
	base, index := s.alloc(1), s.alloc(1)
	c.compileArrayBase(s, e.Base, base)
	c.compileExpr(s, e.Index, contextScalar, index)
	c.emitModuleCall(s, "av_get", []int{base, index}, dst)
}

func (c *Compiler) compileHashIndex(s *scope, e *syntax.HashIndexExpr, dst int) {
	base, key := s.alloc(1), s.alloc(1)
	c.compileElementBase(s, e.Base, '%', base)
	c.compileExpr(s, e.Key, contextScalar, key)
	c.emitModuleCall(s, "hv_get", []int{base, key}, dst)
}

func (c *Compiler) compileArrayBase(s *scope, e syntax.Expr, dst int) {
	if v, ok := e.(*syntax.VarExpr); ok && v.Sigil == '$' && v.Name == "_" && !v.Deref && v.Base == nil {
		c.compileVarContainer(s, &syntax.VarExpr{Sigil: '@', Name: "_"}, dst)
		return
	}
	c.compileElementBase(s, e, '@', dst)
}

func (c *Compiler) compileLValueArrayBase(s *scope, e syntax.Expr, dst int) {
	if v, ok := e.(*syntax.VarExpr); ok && v.Sigil == '$' && v.Name == "_" && !v.Deref && v.Base == nil {
		c.compileVarContainer(s, &syntax.VarExpr{Sigil: '@', Name: "_"}, dst)
		return
	}
	c.compileLValueContainer(s, e, '@', dst)
}

func (c *Compiler) compileElementBase(s *scope, e syntax.Expr, sigil byte, dst int) {
	if v, ok := e.(*syntax.VarExpr); ok && v.Sigil == '$' && !v.Deref && v.Base == nil {
		if _, found := s.lookupLocal(s.key(v)); found {
			c.compileVar(s, v, contextScalar, dst)
			return
		}
		if _, global := c.fileGlobals[s.key(v)]; global {
			c.compileVar(s, v, contextScalar, dst)
			return
		}
		container := &syntax.VarExpr{Sigil: sigil, Name: v.Name, Package: v.Package}
		c.compileVarContainer(s, container, dst)
		return
	}
	if v, ok := e.(*syntax.VarExpr); ok && v.Sigil == '$' && v.Deref && v.Base == nil {
		ref := &syntax.VarExpr{Sigil: '$', Name: v.Name, Package: v.Package}
		value := s.alloc(1)
		c.compileVar(s, ref, contextScalar, value)
		c.ensureContainer(s, value, -1, sigil, dst, ref)
		return
	}
	if v, ok := e.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') && !v.Deref && v.Base == nil {
		c.compileVarContainer(s, v, dst)
		return
	}
	c.compileExpr(s, e, contextScalar, dst)
}

func (c *Compiler) compileLValueContainer(s *scope, e syntax.Expr, sigil byte, dst int) {
	switch n := e.(type) {
	case *syntax.VarExpr:
		if n.Deref || n.Base != nil {
			value := s.alloc(1)
			if n.Base != nil {
				c.compileLValueContainer(s, n.Base, sigil, value)
				s.emitMove(dst, value)
			} else {
				ref := &syntax.VarExpr{Sigil: '$', Name: n.Name, Package: n.Package}
				c.compileVar(s, ref, contextScalar, value)
				c.ensureContainer(s, value, -1, sigil, dst, ref)
			}
			return
		}
		if n.Sigil == '@' || n.Sigil == '%' {
			c.compileVarContainer(s, n, dst)
			return
		}
		if n.Sigil == '$' {
			_, local := s.lookupLocal(s.key(n))
			_, global := c.fileGlobals[s.key(n)]
			if !local && !global {
				container := &syntax.VarExpr{Sigil: sigil, Name: n.Name, Package: n.Package}
				c.compileVarContainer(s, container, dst)
				return
			}
			value := s.alloc(1)
			c.compileVar(s, n, contextScalar, value)
			c.ensureContainer(s, value, -1, sigil, dst, n)
			return
		}
	case *syntax.IndexExpr:
		base, index := s.alloc(1), s.alloc(1)
		c.compileLValueArrayBase(s, n.Base, base)
		c.compileExpr(s, n.Index, contextScalar, index)
		cell := s.alloc(1)
		c.emitModuleCall(s, "av_lcell", []int{base, index}, cell)
		c.ensureContainer(s, cell, cell, sigil, dst, n)
		return
	case *syntax.HashIndexExpr:
		base, key := s.alloc(1), s.alloc(1)
		c.compileLValueContainer(s, n.Base, '%', base)
		c.compileExpr(s, n.Key, contextScalar, key)
		cell := s.alloc(1)
		c.emitModuleCall(s, "hv_lcell", []int{base, key}, cell)
		c.ensureContainer(s, cell, cell, sigil, dst, n)
		return
	}
	value := s.alloc(1)
	c.compileExpr(s, e, contextScalar, value)
	c.ensureContainer(s, value, -1, sigil, dst, e)
}

func (c *Compiler) ensureContainer(s *scope, value int, cell int, sigil byte, dst int, node syntax.Node) {
	actual := value
	if cell >= 0 {
		actual = s.alloc(1)
		c.emitMethodCall(s, cell, "get", nil, actual)
	}
	have := s.asm.newLabel()
	create := s.asm.newLabel()
	end := s.asm.newLabel()
	s.asm.jmpIf(bytecode.OpJMPNIL, actual, create)
	s.asm.bind(have)
	if sigil == '%' {
		c.emitModuleCall(s, "as_hv", []int{actual}, dst)
	} else {
		c.emitModuleCall(s, "as_av", []int{actual}, dst)
	}
	s.asm.jmp(end)
	s.asm.bind(create)
	created := s.alloc(1)
	if sigil == '%' {
		c.emitNewHV(s, created)
	} else {
		c.emitNewAV(s, created)
	}
	if cell >= 0 {
		discard := s.alloc(1)
		c.emitMethodCall(s, cell, "set", []int{created}, discard)
	} else {
		c.compileLValueWrite(s, node.(syntax.Expr), created)
	}
	s.emitMove(dst, created)
	s.asm.bind(end)
}

func (c *Compiler) compileSlice(s *scope, e *syntax.SliceExpr, ctx exprContext, dst int) {
	base := s.alloc(1)
	if v, ok := e.Base.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') {
		c.compileVarContainer(s, v, base)
	} else {
		c.compileExpr(s, e.Base, contextScalar, base)
	}
	indices := s.alloc(1)
	c.compileSliceIndices(s, e.Indices, indices)
	result := s.alloc(1)
	c.emitModuleCall(s, "av_slice", []int{base, indices}, result)
	if ctx == contextScalar {
		c.emitModuleCall(s, "list_scalar", []int{result}, dst)
	} else {
		s.emitMove(dst, result)
	}
}

func (c *Compiler) compileSliceWrite(s *scope, e *syntax.SliceExpr, values int) {
	base := s.alloc(1)
	if v, ok := e.Base.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') {
		c.compileVarContainer(s, v, base)
	} else {
		c.compileExpr(s, e.Base, contextScalar, base)
	}
	indices := s.alloc(1)
	c.compileSliceIndices(s, e.Indices, indices)
	c.emitModuleCall(s, "av_slice_set", []int{base, indices, values}, base)
}

func (c *Compiler) compileSliceIndices(s *scope, exprs []syntax.Expr, dst int) {
	c.emitNewAV(s, dst)
	for _, index := range exprs {
		_, isRange := index.(*syntax.RangeExpr)
		if isRange || isListExpr(index) {
			part := s.alloc(1)
			c.compileExpr(s, index, contextList, part)
			c.emitModuleCall(s, "av_concat", []int{dst, part}, dst)
			continue
		}
		value := s.alloc(1)
		c.compileExpr(s, index, contextScalar, value)
		c.emitModuleCall(s, "av_push_value", []int{dst, value}, dst)
	}
}

func (c *Compiler) compileLValueRead(s *scope, e syntax.Expr, dst int) {
	switch n := e.(type) {
	case *syntax.VarExpr:
		c.compileVar(s, n, contextScalar, dst)
	case *syntax.IndexExpr:
		c.compileIndex(s, n, dst)
	case *syntax.HashIndexExpr:
		c.compileHashIndex(s, n, dst)
	case *syntax.UnaryExpr:
		if n.Op == "lastidx" {
			c.compileUnary(s, n, dst)
			return
		}
		c.failNode(n, "invalid assignment target")
	case *syntax.SliceExpr:
		c.compileSlice(s, n, contextScalar, dst)
	default:
		c.failNode(e, "invalid assignment target %T", e)
	}
}

func (c *Compiler) compileLValueWrite(s *scope, e syntax.Expr, value int) {
	switch n := e.(type) {
	case *syntax.VarExpr:
		if n.Deref || n.Base != nil {
			if n.Sigil != '$' {
				c.failNode(n, "array/hash dereference requires list assignment")
				return
			}
			cell := s.alloc(1)
			c.compileDerefVar(s, n, cell)
			discard := s.alloc(1)
			c.emitMethodCall(s, cell, "set", []int{value}, discard)
			return
		}
		if n.Sigil != '$' {
			c.failNode(n, "array/hash assignment requires list context")
			return
		}
		if strings.HasPrefix(n.Name, "#") {
			name := strings.TrimPrefix(n.Name, "#")
			av := &syntax.VarExpr{Sigil: '@', Name: name, Package: n.Package}
			container := s.alloc(1)
			c.compileVarContainer(s, av, container)
			c.emitModuleCall(s, "as_av", []int{container}, container)
			discard := s.alloc(1)
			c.emitModuleCall(s, "av_set_last", []int{container, value}, discard)
			return
		}
		if n.Name == "@" {
			discard := s.alloc(1)
			c.emitModuleCall(s, "set_err", []int{value}, discard)
			return
		}
		slot, level, ok := s.lookupLocalLevel(s.key(n))
		if !ok {
			if _, global := c.fileGlobals[s.key(n)]; global {
				c.compileGlobalWrite(s, n, value)
				return
			}
			if n.Package != "" {
				key := s.key(n)
				c.fileGlobals[key] = globalName(key)
				c.compileGlobalWrite(s, n, value)
				return
			}
			c.failNode(n, "undeclared variable %s", n.String())
			return
		}
		if level >= 0 {
			cell := s.alloc(1)
			s.emit(bytecode.OpGETUPVAR, uint32(cell), uint32(slot), uint32(level))
			discard := s.alloc(1)
			c.emitMethodCall(s, cell, "set", []int{value}, discard)
		} else {
			discard := s.alloc(1)
			c.emitMethodCall(s, slot, "set", []int{value}, discard)
		}
	case *syntax.IndexExpr:
		base, index := s.alloc(1), s.alloc(1)
		c.compileLValueArrayBase(s, n.Base, base)
		c.compileExpr(s, n.Index, contextScalar, index)
		c.emitModuleCall(s, "av_set", []int{base, index, value}, base)
	case *syntax.HashIndexExpr:
		base, key := s.alloc(1), s.alloc(1)
		c.compileLValueContainer(s, n.Base, '%', base)
		c.compileExpr(s, n.Key, contextScalar, key)
		c.emitModuleCall(s, "hv_set", []int{base, key, value}, base)
	case *syntax.SliceExpr:
		list := s.alloc(1)
		c.emitModuleCall(s, "list_from_value", []int{value}, list)
		c.compileSliceWrite(s, n, list)
	default:
		c.failNode(e, "invalid assignment target %T", e)
	}
}

func (c *Compiler) compileCall(s *scope, e *syntax.CallExpr, ctx exprContext, dst int) {
	name := e.Name
	if full, ok := c.resolveSub(s, name); ok {
		c.compileUserCall(s, e, full, ctx, dst)
		return
	}
	if name == "__PACKAGE__" {
		c.compileStringLiteral(s, dst, s.packageName)
		return
	}
	if name == "__FILE__" {
		c.compileStringLiteral(s, dst, c.file)
		return
	}
	if name == "__LINE__" {
		c.compileInteger(s, dst, int64(e.Pos().Line))
		return
	}
	if name == "__SUB__" {
		c.emitModuleCall(s, "current_sub", nil, dst)
		return
	}
	if name == "wantarray" {
		if s.wantSlot < 0 {
			s.emit(bytecode.OpLOADNIL, uint32(dst))
		} else {
			c.emitModuleCall(s, "want", []int{s.wantSlot}, dst)
		}
		return
	}
	if e.Block != nil {
		switch name {
		case "map", "grep":
			c.compileMapGrep(s, e, ctx, dst)
			return
		case "sort":
			c.compileSortBlock(s, e, dst)
			return
		}
	}
	switch name {
	case "print", "say", "printf":
		args := e.Args
		method := map[string]string{"print": "print_list", "say": "say_list", "printf": "printf_list"}[name]
		if len(args) > 0 {
			if handle, ok := args[0].(*syntax.HandleExpr); ok {
				switch handle.Name {
				case "STDERR":
					method = map[string]string{"print": "print_err_list", "say": "say_err_list", "printf": "printf_err_list"}[name]
				case "STDOUT":
					// Keep the standard-output method selected above.
				default:
					c.failNode(handle, "unsupported output handle %s", handle.Name)
					return
				}
				args = args[1:]
			}
		}
		list := s.alloc(1)
		c.compileArgsList(s, args, list)
		c.emitModuleCall(s, method, []int{list}, dst)
	case "readline":
		if len(e.Args) == 1 {
			if h, ok := e.Args[0].(*syntax.HandleExpr); ok {
				if h.Name != "STDIN" {
					c.failNode(h, "unsupported input handle %s", h.Name)
					return
				}
				c.emitModuleCall(s, "readline_stdin", nil, dst)
				return
			}
		}
		c.failNode(e, "readline is only supported for <STDIN>")
		return
	case "split":
		c.compileSplit(s, e, ctx, dst)
	case "sprintf", "join", "die", "warn", "exit":
		list := s.alloc(1)
		c.compileArgsList(s, e.Args, list)
		method := map[string]string{
			"sprintf": "sprintf_list", "join": "join_list", "split": "split_list",
			"die": "die_list", "warn": "warn_list", "exit": "exit_list",
		}[name]
		c.emitModuleCall(s, method, []int{list}, dst)
	case "require":
		c.compileRequire(s, e, dst)
	case "push", "unshift", "splice":
		c.compileArrayMutation(s, e, dst)
	case "pop", "shift":
		if len(e.Args) == 0 && s.kind == 1 {
			av := s.alloc(1)
			c.compileVarContainer(s, &syntax.VarExpr{Sigil: '@', Name: "_"}, av)
			c.emitModuleCall(s, name, []int{av}, dst)
			return
		}
		if len(e.Args) != 1 {
			c.failNode(e, "%s expects one array", name)
			return
		}
		av := s.alloc(1)
		c.compileContainerExpr(s, e.Args[0], av)
		c.emitModuleCall(s, name, []int{av}, dst)
	case "sort", "reverse":
		if name == "reverse" && len(e.Args) == 1 && !isListExpr(e.Args[0]) {
			value := s.alloc(1)
			c.compileExpr(s, e.Args[0], contextScalar, value)
			c.emitModuleCall(s, "reverse", []int{value}, dst)
			return
		}
		list := s.alloc(1)
		c.compileArgsList(s, e.Args, list)
		method := "sort_values"
		if name == "reverse" {
			method = "reverse_values"
		}
		c.emitModuleCall(s, method, []int{list}, dst)
	case "keys", "values":
		if len(e.Args) != 1 {
			c.failNode(e, "%s expects one hash", name)
			return
		}
		hv := s.alloc(1)
		c.compileContainerExpr(s, e.Args[0], hv)
		if ctx == contextScalar {
			c.emitModuleCall(s, name+"_count", []int{hv}, dst)
		} else {
			c.emitModuleCall(s, name, []int{hv}, dst)
		}
	case "each":
		if len(e.Args) != 1 {
			c.failNode(e, "each expects one hash or array")
			return
		}
		hv := s.alloc(1)
		c.compileContainerExpr(s, e.Args[0], hv)
		if ctx == contextScalar {
			c.emitModuleCall(s, "each_one", []int{hv}, dst)
		} else {
			c.emitModuleCall(s, "each", []int{hv}, dst)
		}
	case "localtime", "gmtime":
		if len(e.Args) > 1 {
			c.failNode(e, "%s expects zero or one argument", name)
			return
		}
		tv := s.alloc(1)
		if len(e.Args) == 1 {
			c.compileExpr(s, e.Args[0], contextScalar, tv)
		} else {
			s.emit(bytecode.OpLOADNIL, uint32(tv))
		}
		want := s.alloc(1)
		if ctx == contextList {
			c.compileInteger(s, want, 2)
		} else {
			c.compileInteger(s, want, 1)
		}
		c.emitModuleCall(s, name, []int{tv, want}, dst)
	case "exists", "delete":
		if len(e.Args) == 1 {
			if idx, ok := e.Args[0].(*syntax.HashIndexExpr); ok {
				hv, key := s.alloc(1), s.alloc(1)
				c.compileElementBase(s, idx.Base, '%', hv)
				c.compileExpr(s, idx.Key, contextScalar, key)
				c.emitModuleCall(s, name, []int{hv, key}, dst)
				return
			}
			if idx, ok := e.Args[0].(*syntax.IndexExpr); ok {
				av, key := s.alloc(1), s.alloc(1)
				c.compileArrayBase(s, idx.Base, av)
				c.compileExpr(s, idx.Index, contextScalar, key)
				c.emitModuleCall(s, name, []int{av, key}, dst)
				return
			}
		}
		if len(e.Args) != 2 {
			c.failNode(e, "%s expects a container and key", name)
			return
		}
		hv, key := s.alloc(1), s.alloc(1)
		c.compileContainerExpr(s, e.Args[0], hv)
		c.compileExpr(s, e.Args[1], contextScalar, key)
		c.emitModuleCall(s, name, []int{hv, key}, dst)
	case "chomp", "chop":
		c.compileChomp(s, e, name, dst)
	case "scalar":
		if len(e.Args) != 1 {
			c.failNode(e, "scalar expects one expression")
			return
		}
		c.compileExpr(s, e.Args[0], contextScalar, dst)
	case "undef":
		c.compileUndef(s, e, dst)
	case "bless":
		if len(e.Args) < 1 || len(e.Args) > 2 {
			c.failNode(e, "bless expects a reference and optional class")
			return
		}
		value, klass := s.alloc(1), s.alloc(1)
		c.compileExpr(s, e.Args[0], contextScalar, value)
		if len(e.Args) == 2 {
			c.compileExpr(s, e.Args[1], contextScalar, klass)
		} else {
			c.compileStringLiteral(s, klass, s.packageName)
		}
		c.emitModuleCall(s, "bless", []int{value, klass}, dst)
	default:
		args := make([]int, len(e.Args))
		for i, arg := range e.Args {
			args[i] = s.alloc(1)
			c.compileExpr(s, arg, contextScalar, args[i])
		}
		if msg, ok := unsupportedFunction(name); ok {
			c.failNode(e, "%s", msg)
			return
		}
		switch name {
		case "Dumper":
			list := s.alloc(1)
			c.compileArgsList(s, e.Args, list)
			c.emitModuleCall(s, "dumper_dump", []int{list}, dst)
			return
		case "Data::Dumper::Load":
			if len(args) != 1 {
				c.failNode(e, "Data::Dumper::Load expects one argument")
				return
			}
			if lit, ok := plainStringLiteral(e.Args[0]); ok {
				if !isSafeDumperLiteral(lit) {
					c.failNode(e, "Data::Dumper parse error")
					return
				}
			}
			c.emitModuleCall(s, "dumper_load", args, dst)
			return
		case "Data::Dumper::LoadVars":
			if len(args) != 1 {
				c.failNode(e, "Data::Dumper::LoadVars expects one argument")
				return
			}
			if lit, ok := plainStringLiteral(e.Args[0]); ok {
				if !isSafeDumperLiteral(lit) {
					c.failNode(e, "Data::Dumper parse error")
					return
				}
			}
			c.emitModuleCall(s, "dumper_load_vars", args, dst)
			return
		}
		switch name {
		case "JSON::PP::true", "JSON::true":
			c.emitModuleCall(s, "json_true", nil, dst)
			return
		case "JSON::PP::false", "JSON::false":
			c.emitModuleCall(s, "json_false", nil, dst)
			return
		case "JSON::PP::is_bool", "JSON::is_bool":
			if len(args) != 1 {
				c.failNode(e, "%s expects one argument", name)
				return
			}
			c.emitModuleCall(s, "json_is_bool", args, dst)
			return
		case "JSON::PP::encode_json", "JSON::encode_json", "encode_json":
			if len(args) != 1 {
				c.failNode(e, "%s expects one argument", name)
				return
			}
			c.emitModuleCall(s, "json_encode_json", args, dst)
			return
		case "JSON::PP::decode_json", "JSON::decode_json", "decode_json":
			if len(args) != 1 {
				c.failNode(e, "%s expects one argument", name)
				return
			}
			c.emitModuleCall(s, "json_decode_json", args, dst)
			return
		case "YAML::Dump":
			if len(args) != 1 {
				c.failNode(e, "YAML::Dump expects one argument")
				return
			}
			c.emitModuleCall(s, "yaml_dump", args, dst)
			return
		case "YAML::Load":
			if len(args) != 1 {
				c.failNode(e, "YAML::Load expects one argument")
				return
			}
			c.emitModuleCall(s, "yaml_load", args, dst)
			return
		case "File::Basename::basename":
			if len(args) < 1 {
				c.failNode(e, "basename expects one argument")
				return
			}
			c.emitModuleCall(s, "basename_fn", args, dst)
			return
		case "File::Basename::dirname":
			if len(args) < 1 {
				c.failNode(e, "dirname expects one argument")
				return
			}
			c.emitModuleCall(s, "dirname_fn", args, dst)
			return
		case "Encode::encode_utf8":
			if len(args) != 1 {
				c.failNode(e, "encode_utf8 expects one argument")
				return
			}
			c.emitModuleCall(s, "encode_utf8_fn", args, dst)
			return
		case "Getopt::Long::GetOptions":
			{
				list := s.alloc(1)
				c.compileArgsList(s, e.Args, list)
				c.emitModuleCall(s, "getopt_long_getoptions", []int{list}, dst)
				return
			}
		}
		if !isKnownScalarBuiltin(name) {
			c.failNode(e, "unknown function %s", name)
			return
		}
		c.emitModuleCall(s, name, args, dst)
	}
}

func (c *Compiler) compileMapGrep(s *scope, e *syntax.CallExpr, ctx exprContext, dst int) {
	if len(e.Args) == 0 {
		c.failNode(e, "%s block form expects a list", e.Name)
		return
	}
	loopN, loopSP := s.nlocals, s.sp
	s.pushLocals()
	underscore := &syntax.VarExpr{Sigil: '$', Name: "_"}
	slot, err := s.defineLocal(s.key(underscore), "$_")
	if err != nil {
		c.failNode(e, "%v", err)
		return
	}
	input := s.alloc(1)
	if len(e.Args) == 1 {
		c.compileExpr(s, e.Args[0], contextList, input)
	} else {
		c.compileArgsList(s, e.Args, input)
	}
	result := s.alloc(1)
	c.emitNewAV(s, result)
	index := s.alloc(1)
	c.compileInteger(s, index, 0)
	start := s.asm.newLabel()
	bodyLabel := s.asm.newLabel()
	continueLabel := s.asm.newLabel()
	end := s.asm.newLabel()
	s.asm.bind(start)
	size := s.alloc(1)
	c.emitModuleCall(s, "av_size", []int{input}, size)
	cond := s.alloc(2)
	s.emitMove(cond, index)
	s.emitMove(cond+1, size)
	s.emit(bytecode.OpLT, uint32(cond))
	s.asm.jmpIf(bytecode.OpJMPNOT, cond, end)
	cell := s.alloc(1)
	c.emitModuleCall(s, "av_cell", []int{input, index}, cell)
	s.emitMove(slot, cell)
	s.asm.bind(bodyLabel)
	s.loops = append(s.loops, loopInfo{breakLabel: end, continueLabel: continueLabel, redoLabel: bodyLabel})
	if e.Name == "map" {
		value := s.alloc(1)
		c.compileBodyValue(s, e.Block.Body, contextList, value)
		c.emitModuleCall(s, "av_concat", []int{result, value}, result)
	} else {
		value := s.alloc(1)
		c.compileBodyValue(s, e.Block.Body, contextScalar, value)
		keep := s.alloc(1)
		c.emitTruthy(s, value, keep)
		s.asm.jmpIf(bytecode.OpJMPNOT, keep, continueLabel)
		c.emitModuleCall(s, "av_push_cell", []int{result, cell}, result)
	}
	s.loops = s.loops[:len(s.loops)-1]
	s.asm.bind(continueLabel)
	s.emit(bytecode.OpADDI, uint32(index), 1)
	s.asm.jmp(start)
	s.asm.bind(end)
	if ctx == contextScalar {
		count := s.alloc(1)
		c.emitModuleCall(s, "av_size", []int{result}, count)
		s.emitMove(dst, count)
	} else {
		s.emitMove(dst, result)
	}
	s.popLocals(loopN, loopSP)
}

func (c *Compiler) compileSortBlock(s *scope, e *syntax.CallExpr, dst int) {
	if len(e.Args) == 0 {
		c.failNode(e, "sort block form expects a list")
		return
	}
	input := s.alloc(1)
	if len(e.Args) == 1 {
		c.compileExpr(s, e.Args[0], contextList, input)
	} else {
		c.compileArgsList(s, e.Args, input)
	}

	child := newScope(c)
	child.nlocals = 3
	child.sp = 3
	child.maxsp = 3
	child.localNames = []string{"", "$a", "$b"}
	child.localScopes[0]["$:main:a"] = 1
	child.localScopes[0]["$:main:b"] = 2
	child.emit(bytecode.OpENTER, uint32(2)<<18)
	result := child.alloc(1)
	c.compileBodyValue(child, e.Block.Body, contextScalar, result)
	child.emit(bytecode.OpRETURN, uint32(result))
	child.emit(bytecode.OpSTOP)
	if err := child.finish(); err != nil {
		c.failNode(e, "%v", err)
		return
	}
	index := s.irep.AddChild(child.irep)
	proc := s.alloc(1)
	s.emit(bytecode.OpLAMBDA, uint32(proc), uint32(index))
	c.emitModuleCall(s, "sort_with", []int{input, proc}, dst)
}

func isKnownScalarBuiltin(name string) bool {
	switch name {
	case "defined", "ref", "length", "substr", "index", "rindex", "lc", "uc", "lcfirst", "ucfirst",
		"chr", "ord", "hex", "oct", "quotemeta", "abs", "int", "sqrt", "sin", "cos", "atan2", "log", "exp",
		"rand", "srand", "time", "localtime", "gmtime":
		return true
	}
	return false
}

func (c *Compiler) scalarArgExpr(s *scope, e syntax.Expr) bool {
	if call, ok := e.(*syntax.CallExpr); ok {
		if _, isSub := c.resolveSub(s, call.Name); isSub {
			return false
		}
		if call.Name == "localtime" || call.Name == "gmtime" {
			return false
		}
	}
	return needsScalarWrap(e)
}

func (c *Compiler) compileArgsList(s *scope, args []syntax.Expr, dst int) {
	c.emitNewAV(s, dst)
	for _, arg := range args {
		if cell, ok := c.simpleCellTarget(s, arg); ok {
			c.emitModuleCall(s, "av_push_cell", []int{dst, cell}, dst)
			continue
		}
		if c.scalarArgExpr(s, arg) {
			value := s.alloc(1)
			c.compileExpr(s, arg, contextScalar, value)
			c.emitModuleCall(s, "av_push_value", []int{dst, value}, dst)
			continue
		}
		part := s.alloc(1)
		c.compileExpr(s, arg, contextList, part)
		c.emitModuleCall(s, "av_concat", []int{dst, part}, dst)
	}
}

func (c *Compiler) compileContainerExpr(s *scope, e syntax.Expr, dst int) {
	if v, ok := e.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%' || v.Deref || v.Base != nil) {
		if v.Deref || v.Base != nil {
			c.compileLValueContainer(s, v, v.Sigil, dst)
		} else {
			c.compileVarContainer(s, v, dst)
		}
		return
	}
	c.compileExpr(s, e, contextScalar, dst)
}

func (c *Compiler) compileArrayMutation(s *scope, e *syntax.CallExpr, dst int) {
	if len(e.Args) == 0 {
		c.failNode(e, "%s expects an array", e.Name)
		return
	}
	av := s.alloc(1)
	c.compileContainerExpr(s, e.Args[0], av)
	rest := s.alloc(1)
	c.emitNewAV(s, rest)
	for _, arg := range e.Args[1:] {
		part := s.alloc(1)
		c.compileExpr(s, arg, contextList, part)
		c.emitModuleCall(s, "av_concat", []int{rest, part}, rest)
	}
	method := map[string]string{"push": "push_list", "unshift": "unshift_list", "splice": "splice_list"}[e.Name]
	c.emitModuleCall(s, method, []int{av, rest}, dst)
}

func (c *Compiler) compileUndef(s *scope, e *syntax.CallExpr, dst int) {
	if len(e.Args) == 0 {
		s.emit(bytecode.OpLOADNIL, uint32(dst))
		return
	}
	if len(e.Args) != 1 {
		c.failNode(e, "undef expects one lvalue")
		return
	}
	target := e.Args[0]
	nilReg := s.alloc(1)
	s.emit(bytecode.OpLOADNIL, uint32(nilReg))
	if v, ok := target.(*syntax.VarExpr); ok && (v.Sigil == '@' || v.Sigil == '%') {
		container := s.alloc(1)
		c.compileVarContainer(s, v, container)
		method := "av_clear"
		if v.Sigil == '%' {
			method = "hv_clear"
		}
		c.emitModuleCall(s, method, []int{container}, container)
	} else {
		c.compileLValueWrite(s, target, nilReg)
	}
	s.emitMove(dst, nilReg)
}

func (c *Compiler) compileChomp(s *scope, e *syntax.CallExpr, name string, dst int) {
	if len(e.Args) > 1 {
		c.failNode(e, "%s expects one lvalue in v0.1", name)
		return
	}
	var target syntax.Expr = &syntax.VarExpr{Sigil: '$', Name: "_"}
	if len(e.Args) == 1 {
		target = e.Args[0]
	}
	old := s.alloc(1)
	c.compileLValueRead(s, target, old)
	pair := s.alloc(1)
	c.emitModuleCall(s, name, []int{old}, pair)
	zero, one := s.alloc(1), s.alloc(1)
	c.compileInteger(s, zero, 0)
	c.compileInteger(s, one, 1)
	newValue := s.alloc(1)
	c.emitModuleCall(s, "av_get", []int{pair, zero}, newValue)
	c.compileLValueWrite(s, target, newValue)
	c.emitModuleCall(s, "av_get", []int{pair, one}, dst)
}

func (c *Compiler) compileEval(s *scope, e *syntax.EvalExpr, ctx exprContext, dst int) {
	c.compileEvalBody(s, e.Body, ctx, dst, e)
}

func (c *Compiler) compileEvalBody(s *scope, body []syntax.Stmt, ctx exprContext, dst int, node syntax.Node) {
	child := newSubScope(c, s, s.packageName, true)
	child.localScopes[0]["@::_"] = 1
	child.emit(bytecode.OpENTER, uint32(2)<<18)
	result := child.alloc(1)
	c.compileBodyValue(child, body, contextList, result)
	copy := child.alloc(1)
	c.emitModuleCall(child, "av_copy_values", []int{result}, copy)
	child.emit(bytecode.OpRETURN, uint32(copy))
	child.emit(bytecode.OpSTOP)
	if err := child.finish(); err != nil {
		c.failNode(node, "%v", err)
		return
	}
	index := s.irep.AddChild(child.irep)
	lambda := s.alloc(1)
	s.emit(bytecode.OpLAMBDA, uint32(lambda), uint32(index))
	want := s.alloc(1)
	switch ctx {
	case contextVoid:
		c.compileInteger(s, want, 0)
	case contextList:
		c.compileInteger(s, want, 2)
	default:
		c.compileInteger(s, want, 1)
	}
	ret := s.alloc(1)
	c.emitModuleCall(s, "eval_block", []int{lambda, want}, ret)
	if ctx == contextScalar || ctx == contextVoid {
		c.emitModuleCall(s, "list_scalar", []int{ret}, dst)
	} else {
		s.emitMove(dst, ret)
	}
}

func unsupportedFunction(name string) (string, bool) {
	if strings.HasPrefix(name, "SUPER::") {
		return "SUPER is not supported", true
	}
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
	case "open", "close", "read", "sysread", "syswrite", "opendir", "readdir", "closedir", "stat", "lstat":
		return "file I/O is not supported", true
	case "Data::Dumper::Load", "Data::Dumper::LoadVars":
		return "", false
	}
	return "", false
}

func (c *Compiler) compileRequire(s *scope, e *syntax.CallExpr, dst int) {
	if len(e.Args) != 1 {
		c.failNode(e, "require expects one argument")
		return
	}
	if lit, ok := plainStringLiteral(e.Args[0]); ok {
		name := lit
		// if looks like module name (no /, no .pm at end maybe), load as module
		if !strings.Contains(name, "/") && !strings.HasSuffix(name, ".pm") {
			if err := c.loadModule(s, name, e); err != nil {
				c.failNode(e, "%s", err.Error())
				return
			}
			c.compileInteger(s, dst, 1)
			return
		}
		// file path require
		path := name
		if !filepath.IsAbs(path) {
			path = filepath.Join(c.baseDir, path)
		}
		if err := c.loadFile(s, path, "", e); err != nil {
			c.failNode(e, "%v", err)
			return
		}
		c.compileInteger(s, dst, 1)
		return
	}
	// dynamic require - not supported for now
	c.failNode(e, "dynamic require is not supported")
}

func plainStringLiteral(e syntax.Expr) (string, bool) {
	switch v := e.(type) {
	case *syntax.StringExpr:
		if len(v.Parts) == 1 && v.Parts[0].Expr == nil {
			return v.Parts[0].Text, true
		}
	case *syntax.LiteralExpr:
		if s, ok := v.Value.(string); ok {
			return s, true
		}
	}
	return "", false
}

func isSafeDumperLiteral(s string) bool {
	i := 0
	for i < len(s) {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			i++
			continue
		}
		if c == '#' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		}
		if c == '$' {
			i++
			for i < len(s) && ((s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') || (s[i] >= '0' && s[i] <= '9') || s[i] == '_') {
				i++
			}
			continue
		}
		if c == '\'' {
			i++
			for i < len(s) {
				if s[i] == '\'' {
					i++
					break
				}
				if s[i] == '\\' && i+1 < len(s) {
					i += 2
				} else {
					i++
				}
			}
			continue
		}
		if c == '"' {
			i++
			for i < len(s) {
				if s[i] == '"' {
					i++
					break
				}
				if s[i] == '\\' && i+1 < len(s) {
					i += 2
				} else {
					i++
				}
			}
			continue
		}
		if c == '{' || c == '}' || c == '[' || c == ']' || c == '(' || c == ')' || c == ',' || c == ';' || c == '\\' {
			i++
			continue
		}
		if c == '=' {
			if i+1 < len(s) && s[i+1] == '>' {
				i += 2
			} else {
				i++
			}
			continue
		}
		if c == '-' {
			if i+1 < len(s) && s[i+1] == '>' {
				i += 2
				continue
			}
			if i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
				i++
				for i < len(s) && s[i] >= '0' && s[i] <= '9' {
					i++
				}
				if i < len(s) && s[i] == '.' {
					i++
					for i < len(s) && s[i] >= '0' && s[i] <= '9' {
						i++
					}
				}
				continue
			}
			return false
		}
		if c >= '0' && c <= '9' {
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
			}
			if i < len(s) && s[i] == '.' {
				i++
				for i < len(s) && s[i] >= '0' && s[i] <= '9' {
					i++
				}
			}
			if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
				i++
				if i < len(s) && (s[i] == '+' || s[i] == '-') {
					i++
				}
				for i < len(s) && s[i] >= '0' && s[i] <= '9' {
					i++
				}
			}
			continue
		}
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_' {
			start := i
			for i < len(s) && ((s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') || (s[i] >= '0' && s[i] <= '9') || s[i] == '_') {
				i++
			}
			word := s[start:i]
			if word == "undef" || word == "bless" {
				continue
			}
			if word == "qr" && i < len(s) && (s[i] == '/' || s[i] == '(' || s[i] == '{' || s[i] == '[' || s[i] == '<') {
				delim := s[i]
				i++
				close := delim
				switch delim {
				case '(':
					close = ')'
				case '{':
					close = '}'
				case '[':
					close = ']'
				case '<':
					close = '>'
				}
				for i < len(s) && s[i] != close {
					if s[i] == '\\' && i+1 < len(s) {
						i += 2
					} else {
						i++
					}
				}
				if i < len(s) {
					i++
				}
				for i < len(s) && (s[i] >= 'a' && s[i] <= 'z') {
					i++
				}
				continue
			}
			return false
		}
		return false
	}
	return true
}
