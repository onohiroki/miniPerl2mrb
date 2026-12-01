package compiler

import (
	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

func (c *Compiler) compileMy(s *scope, st *syntax.MyStmt) {
	listContext := st.ListDecl || len(st.Decls) > 1
	for _, decl := range st.Decls {
		if decl.Sigil != '$' {
			listContext = true
		}
	}
	slots := make([]int, len(st.Decls))
	for i, decl := range st.Decls {
		if decl == nil {
			continue
		}
		if st.FileGlobal {
			if _, global := c.fileGlobals[s.key(decl)]; global {
				slots[i] = -1
				tmp := s.alloc(1)
				c.ensureGlobal(s, decl, tmp)
				continue
			}
		}
		slot, err := s.defineLocal(s.key(decl), decl.String())
		if err != nil {
			c.failNode(decl, "%v", err)
			return
		}
		slots[i] = slot
		switch decl.Sigil {
		case '$':
			c.emitNewCell(s, slot, -1)
		case '@':
			c.emitNewAV(s, slot)
		case '%':
			c.emitNewHV(s, slot)
		default:
			c.failNode(decl, "unsupported declaration sigil %q", decl.Sigil)
		}
	}
	if !st.HasInit {
		return
	}
	if listContext {
		list := s.alloc(1)
		c.compileExpr(s, st.Value, contextList, list)
		if len(st.Decls) == 1 {
			decl := st.Decls[0]
			switch decl.Sigil {
			case '@':
				container := slots[0]
				if container < 0 {
					container = s.alloc(1)
					c.ensureGlobal(s, decl, container)
				}
				c.emitModuleCall(s, "av_replace_values", []int{container, list}, container)
			case '%':
				container := slots[0]
				if container < 0 {
					container = s.alloc(1)
					c.ensureGlobal(s, decl, container)
				}
				c.emitModuleCall(s, "hv_replace_pairs", []int{container, list}, container)
			case '$':
				value := s.alloc(1)
				index := s.alloc(1)
				c.compileInteger(s, index, 0)
				c.emitModuleCall(s, "av_get", []int{list, index}, value)
				if slots[0] < 0 {
					c.compileGlobalWrite(s, decl, value)
				} else {
					discard := s.alloc(1)
					c.emitMethodCall(s, slots[0], "set", []int{value}, discard)
				}
			}
			return
		}
		for i, decl := range st.Decls {
			if decl.Sigil == '@' || decl.Sigil == '%' {
				if i != len(st.Decls)-1 {
					c.failNode(decl, "slurpy %s must be the last declaration", decl.String())
					return
				}
				rest := s.alloc(1)
				index := s.alloc(1)
				c.compileInteger(s, index, int64(i))
				c.emitModuleCall(s, "av_tail", []int{list, index}, rest)
				container := slots[i]
				if container < 0 {
					container = s.alloc(1)
					c.ensureGlobal(s, decl, container)
				}
				if decl.Sigil == '@' {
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
			if slots[i] < 0 {
				c.compileGlobalWrite(s, decl, value)
			} else {
				discard := s.alloc(1)
				c.emitMethodCall(s, slots[i], "set", []int{value}, discard)
			}
		}
		return
	}
	value := s.alloc(1)
	c.compileExpr(s, st.Value, contextScalar, value)
	if slots[0] < 0 {
		c.compileGlobalWrite(s, st.Decls[0], value)
	} else {
		discard := s.alloc(1)
		c.emitMethodCall(s, slots[0], "set", []int{value}, discard)
	}
}

func (c *Compiler) compileMyExpr(s *scope, e *syntax.MyExpr, ctx exprContext, dst int) {
	slots := make([]int, len(e.Decls))
	for i, decl := range e.Decls {
		slot, err := s.defineLocal(s.key(decl), decl.String())
		if err != nil {
			c.failNode(decl, "%v", err)
			return
		}
		slots[i] = slot
		if decl.Sigil == '$' {
			c.emitNewCell(s, slot, -1)
		} else if decl.Sigil == '@' {
			c.emitNewAV(s, slot)
		} else if decl.Sigil == '%' {
			c.emitNewHV(s, slot)
		}
	}
	list := s.alloc(1)
	c.compileExpr(s, e.Value, contextList, list)
	for i, decl := range e.Decls {
		if decl.Sigil == '@' {
			c.emitModuleCall(s, "av_replace_values", []int{slots[i], list}, slots[i])
			continue
		}
		value := s.alloc(1)
		index := s.alloc(1)
		c.compileInteger(s, index, int64(i))
		c.emitModuleCall(s, "av_get", []int{list, index}, value)
		discard := s.alloc(1)
		c.emitMethodCall(s, slots[i], "set", []int{value}, discard)
	}
	if ctx == contextScalar {
		count := s.alloc(1)
		c.emitModuleCall(s, "av_size", []int{list}, count)
		s.emitMove(dst, count)
	} else {
		s.emitMove(dst, list)
	}
}

func (c *Compiler) compileOur(s *scope, st *syntax.OurStmt) {
	for _, decl := range st.Decls {
		key := s.key(decl)
		if _, ok := c.fileGlobals[key]; !ok {
			c.fileGlobals[key] = globalName(key)
		}
		container := s.alloc(1)
		c.ensureGlobal(s, decl, container)
		if st.Value == nil {
			continue
		}
		if decl.Sigil == '$' {
			value := s.alloc(1)
			c.compileExpr(s, st.Value, contextScalar, value)
			c.compileGlobalWrite(s, decl, value)
		} else {
			list := s.alloc(1)
			c.compileExpr(s, st.Value, contextList, list)
			if decl.Sigil == '@' {
				c.emitModuleCall(s, "av_replace_values", []int{container, list}, container)
			} else {
				c.emitModuleCall(s, "hv_replace_pairs", []int{container, list}, container)
			}
		}
	}
}

func (c *Compiler) compileUse(s *scope, st *syntax.UseStmt) {
	switch st.Module {
	case "strict", "warnings", "utf8", "feature":
		return
	case "overload":
		c.failNode(st, "overload is not supported")
		return
	case "lib":
		for _, arg := range st.Args {
			if lit, ok := plainStringLiteral(arg); ok {
				c.addLibPath(lit)
			}
		}
		return
	case "Data::Dumper":
		return
	case "JSON", "JSON::PP":
		c.ensureJSONModule(s, st.Module)
		return
	case "YAML", "Getopt::Long", "File::Basename", "Encode":
		c.ensureStubModule(s, st.Module)
		return
	}
	if err := c.loadModule(s, st.Module, st); err != nil {
		c.failNode(st, "%s", err.Error())
	}
}

func (c *Compiler) compileIf(s *scope, st *syntax.IfStmt) {
	end := s.asm.newLabel()
	next := s.asm.newLabel()
	cond := s.alloc(1)
	c.compileExpr(s, st.Cond, contextScalar, cond)
	truth := s.alloc(1)
	c.emitTruthy(s, cond, truth)
	if st.Unless {
		s.asm.jmpIf(bytecode.OpJMPIF, truth, next)
	} else {
		s.asm.jmpIf(bytecode.OpJMPNOT, truth, next)
	}
	for _, child := range st.Then {
		c.compileStmt(s, child)
	}
	s.asm.jmp(end)
	s.asm.bind(next)
	for _, branch := range st.Elifs {
		branchNext := s.asm.newLabel()
		c.compileExpr(s, branch.Cond, contextScalar, cond)
		c.emitTruthy(s, cond, truth)
		s.asm.jmpIf(bytecode.OpJMPNOT, truth, branchNext)
		for _, child := range branch.Body {
			c.compileStmt(s, child)
		}
		s.asm.jmp(end)
		s.asm.bind(branchNext)
	}
	for _, child := range st.Else {
		c.compileStmt(s, child)
	}
	s.asm.bind(end)
}

func (c *Compiler) compileWhile(s *scope, st *syntax.WhileStmt) {
	loopN, loopSP := s.nlocals, s.sp
	s.pushLocals()
	start := s.asm.newLabel()
	continueLabel := s.asm.newLabel()
	end := s.asm.newLabel()
	s.asm.bind(start)
	cond := s.alloc(1)
	c.compileExpr(s, st.Cond, contextScalar, cond)
	truth := s.alloc(1)
	c.emitTruthy(s, cond, truth)
	if st.Until {
		s.asm.jmpIf(bytecode.OpJMPIF, truth, end)
	} else {
		s.asm.jmpIf(bytecode.OpJMPNOT, truth, end)
	}
	s.loops = append(s.loops, loopInfo{label: st.Label, breakLabel: end, continueLabel: continueLabel, redoLabel: start})
	savedN, savedSP := s.nlocals, s.sp
	s.pushLocals()
	for _, child := range st.Body {
		c.compileStmt(s, child)
	}
	s.popLocals(savedN, savedSP)
	s.loops = s.loops[:len(s.loops)-1]
	s.asm.bind(continueLabel)
	s.asm.jmp(start)
	s.asm.bind(end)
	s.popLocals(loopN, loopSP)
}

func (c *Compiler) compileFor(s *scope, st *syntax.ForStmt) {
	loopN, loopSP := s.nlocals, s.sp
	s.pushLocals()
	if st.Init != nil {
		c.compileStmt(s, st.Init)
	}
	start := s.asm.newLabel()
	continueLabel := s.asm.newLabel()
	end := s.asm.newLabel()
	s.asm.bind(start)
	if st.Cond != nil {
		cond := s.alloc(1)
		c.compileExpr(s, st.Cond, contextScalar, cond)
		truth := s.alloc(1)
		c.emitTruthy(s, cond, truth)
		s.asm.jmpIf(bytecode.OpJMPNOT, truth, end)
	}
	s.loops = append(s.loops, loopInfo{label: st.Label, breakLabel: end, continueLabel: continueLabel, redoLabel: start})
	savedN, savedSP := s.nlocals, s.sp
	s.pushLocals()
	for _, child := range st.Body {
		c.compileStmt(s, child)
	}
	s.popLocals(savedN, savedSP)
	s.loops = s.loops[:len(s.loops)-1]
	s.asm.bind(continueLabel)
	if st.Step != nil {
		c.compileStmt(s, st.Step)
	}
	s.asm.jmp(start)
	s.asm.bind(end)
	s.popLocals(loopN, loopSP)
}

func (c *Compiler) compileForeach(s *scope, st *syntax.ForeachStmt) {
	loopN, loopSP := s.nlocals, s.sp
	s.pushLocals()
	var target *syntax.VarExpr
	if st.Var != nil {
		target = st.Var
	} else {
		target = &syntax.VarExpr{Sigil: '$', Name: "_"}
	}
	slot, err := s.defineLocal(s.key(target), target.String())
	if err != nil {
		c.failNode(target, "%v", err)
		return
	}

	list := s.alloc(1)
	c.compileExpr(s, st.List, contextList, list)
	index := s.alloc(1)
	c.compileInteger(s, index, 0)
	start := s.asm.newLabel()
	bodyLabel := s.asm.newLabel()
	continueLabel := s.asm.newLabel()
	end := s.asm.newLabel()
	s.asm.bind(start)
	size := s.alloc(1)
	c.emitModuleCall(s, "av_size", []int{list}, size)
	cond := s.alloc(1)
	c.emitModuleCall(s, "lt_num", []int{index, size}, cond)
	truth := s.alloc(1)
	c.emitTruthy(s, cond, truth)
	s.asm.jmpIf(bytecode.OpJMPNOT, truth, end)
	cell := s.alloc(1)
	c.emitModuleCall(s, "av_cell", []int{list, index}, cell)
	s.emitMove(slot, cell)
	s.asm.bind(bodyLabel)
	s.loops = append(s.loops, loopInfo{label: st.Label, breakLabel: end, continueLabel: continueLabel, redoLabel: bodyLabel})
	for _, child := range st.Body {
		c.compileStmt(s, child)
	}
	s.loops = s.loops[:len(s.loops)-1]
	s.asm.bind(continueLabel)
	one := s.alloc(1)
	c.compileInteger(s, one, 1)
	c.emitModuleCall(s, "add", []int{index, one}, index)
	s.asm.jmp(start)
	s.asm.bind(end)
	s.popLocals(loopN, loopSP)
}

func (c *Compiler) compileJump(s *scope, st *syntax.JumpStmt) {
	if len(s.loops) == 0 {
		c.failNode(st, "%s outside a loop", st.Kind)
		return
	}
	idx := len(s.loops) - 1
	if st.Label != "" {
		found := false
		for i := len(s.loops) - 1; i >= 0; i-- {
			if s.loops[i].label == st.Label {
				idx = i
				found = true
				break
			}
		}
		if !found {
			c.failNode(st, "label %s not found for %s", st.Label, st.Kind)
			return
		}
	}
	loop := s.loops[idx]
	switch st.Kind {
	case "last":
		s.asm.jmp(loop.breakLabel)
	case "next":
		s.asm.jmp(loop.continueLabel)
	case "redo":
		s.asm.jmp(loop.redoLabel)
	default:
		c.failNode(st, "unsupported jump %s", st.Kind)
	}
}

func (c *Compiler) compileDo(s *scope, st *syntax.DoStmt) {
	if !st.Loop {
		savedN, savedSP := s.nlocals, s.sp
		s.pushLocals()
		for _, child := range st.Body {
			c.compileStmt(s, child)
		}
		s.popLocals(savedN, savedSP)
		return
	}
	start := s.asm.newLabel()
	continueLabel := s.asm.newLabel()
	end := s.asm.newLabel()
	s.asm.bind(start)
	s.loops = append(s.loops, loopInfo{breakLabel: end, continueLabel: continueLabel, redoLabel: start})
	savedN, savedSP := s.nlocals, s.sp
	s.pushLocals()
	for _, child := range st.Body {
		c.compileStmt(s, child)
	}
	s.popLocals(savedN, savedSP)
	s.loops = s.loops[:len(s.loops)-1]
	s.asm.bind(continueLabel)
	cond := s.alloc(1)
	c.compileExpr(s, st.Cond, contextScalar, cond)
	truth := s.alloc(1)
	c.emitTruthy(s, cond, truth)
	if st.Until {
		s.asm.jmpIf(bytecode.OpJMPIF, truth, end)
	} else {
		s.asm.jmpIf(bytecode.OpJMPNOT, truth, end)
	}
	s.asm.jmp(start)
	s.asm.bind(end)
}

func (c *Compiler) compileDoExpr(s *scope, e *syntax.DoExpr, ctx exprContext, dst int) {
	savedN, savedSP := s.nlocals, s.sp
	s.pushLocals()
	c.compileBodyValue(s, e.Body, ctx, dst)
	s.popLocals(savedN, savedSP)
}

func (c *Compiler) compileBodyValue(s *scope, body []syntax.Stmt, ctx exprContext, dst int) {
	baseSP := s.sp
	if ctx == contextList {
		c.emitNewAV(s, dst)
	} else {
		s.emit(bytecode.OpLOADNIL, uint32(dst))
	}
	for _, st := range body {
		if expr, ok := st.(*syntax.ExprStmt); ok {
			value := s.alloc(1)
			c.compileExpr(s, expr.X, ctx, value)
			s.emitMove(dst, value)
		} else {
			c.compileStmt(s, st)
			if ctx == contextList {
				empty := s.alloc(1)
				c.emitNewAV(s, empty)
				s.emitMove(dst, empty)
			} else {
				s.emit(bytecode.OpLOADNIL, uint32(dst))
			}
		}
		if s.nlocals > baseSP {
			s.sp = s.nlocals
		} else {
			s.sp = baseSP
		}
	}
}
