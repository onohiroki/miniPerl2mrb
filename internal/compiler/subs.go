package compiler

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

func varKey(v *syntax.VarExpr, pkg string) string {
	if v.Sigil == '@' && v.Name == "_" {
		return "@::_"
	}
	if pkg == "" {
		pkg = v.Package
	}
	return fmt.Sprintf("%c:%s:%s", v.Sigil, pkg, v.Name)
}

func safeName(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func subMethodName(full string) string {
	return "__perl_" + safeName(full)
}

func globalName(key string) string {
	return "$perl_g_" + safeName(key)
}

func (c *Compiler) collectProgram(body []syntax.Stmt, pkg string, top bool) {
	for _, st := range body {
		switch n := st.(type) {
		case *syntax.PackageStmt:
			pkg = n.Name
		case *syntax.SubStmt:
			n.Package = pkg
			full := pkg + "::" + n.Name
			if _, exists := c.subs[full]; exists {
				c.failNode(n, "duplicate subroutine %s", full)
				return
			}
			c.subs[full] = n
			c.subOrder = append(c.subOrder, full)
		case *syntax.MyStmt:
			if top {
				n.FileGlobal = true
				for _, decl := range n.Decls {
					decl.Package = pkg
					key := varKey(decl, pkg)
					c.fileGlobals[key] = globalName(key)
				}
			}
		case *syntax.OurStmt:
			if top {
				for _, decl := range n.Decls {
					decl.Package = pkg
					key := varKey(decl, pkg)
					c.fileGlobals[key] = globalName(key)
				}
			}
		case *syntax.BlockStmt:
			blockTop := false
			for _, child := range n.Body {
				if _, ok := child.(*syntax.PackageStmt); ok {
					blockTop = true
					break
				}
			}
			c.collectProgram(n.Body, pkg, blockTop)
		case *syntax.IfStmt:
			c.collectProgram(n.Then, pkg, false)
			for _, branch := range n.Elifs {
				c.collectProgram(branch.Body, pkg, false)
			}
			c.collectProgram(n.Else, pkg, false)
		case *syntax.WhileStmt:
			c.collectProgram(n.Body, pkg, false)
		case *syntax.ForStmt:
			c.collectProgram(n.Body, pkg, false)
		case *syntax.ForeachStmt:
			c.collectProgram(n.Body, pkg, false)
		case *syntax.DoStmt:
			c.collectProgram(n.Body, pkg, false)
		case *syntax.EvalStmt:
			c.collectProgram(n.Body, pkg, false)
		}
	}
}

func (c *Compiler) resolveSub(s *scope, name string) (string, bool) {
	full := name
	if !strings.Contains(name, "::") {
		full = s.packageName + "::" + name
	}
	_, ok := c.subs[full]
	return full, ok
}

func (c *Compiler) compileSubDefinition(parent *scope, sub *syntax.SubStmt) {
	child := newSubScope(c, nil, sub.Package, false)
	child.localScopes[0]["@::_"] = 1
	child.emit(bytecode.OpENTER, uint32(2)<<18)
	mname := subMethodName(sub.Package + "::" + sub.Name)
	if c.currentSub {
		subName := child.alloc(1)
		c.compileStringLiteral(child, subName, mname)
		subRef := child.alloc(1)
		c.emitModuleCall(child, "named_sub", []int{subName}, subRef)
		push := child.alloc(1)
		c.emitModuleCall(child, "push_sub", []int{subRef}, push)
	}
	result := child.alloc(1)
	c.compileBodyValue(child, sub.Body, contextList, result)
	if c.currentSub {
		push := child.alloc(1)
		c.emitModuleCall(child, "pop_sub", nil, push)
	}
	copy := child.alloc(1)
	c.emitModuleCall(child, "av_copy_values", []int{result}, copy)
	child.emit(bytecode.OpRETURN, uint32(copy))
	child.emit(bytecode.OpSTOP)
	if err := child.finish(); err != nil {
		c.failNode(sub, "%v", err)
		return
	}
	index := parent.irep.AddChild(child.irep)
	pkg := parent.alloc(1)
	name := parent.alloc(1)
	c.compileStringLiteral(parent, pkg, sub.Package)
	c.compileStringLiteral(parent, name, sub.Name)
	c.emitModuleCall(parent, "register_sub", []int{pkg, name}, pkg)
	base := parent.alloc(1)
	parent.emit(bytecode.OpTDEF, uint32(base), parent.sym(mname), uint32(index))
}

func (c *Compiler) compileUserCall(s *scope, e *syntax.CallExpr, full string, ctx exprContext, dst int) {
	args := s.alloc(1)
	c.compileArgsList(s, e.Args, args)
	want := s.alloc(1)
	switch ctx {
	case contextVoid:
		c.compileInteger(s, want, 0)
	case contextScalar:
		c.compileInteger(s, want, 1)
	default:
		c.compileInteger(s, want, 2)
	}
	recv := s.alloc(1)
	s.emit(bytecode.OpLOADSELF, uint32(recv))
	argRegs := []int{recv, args, want}
	base := s.alloc(3)
	s.emitMove(base, argRegs[0])
	s.emitMove(base+1, argRegs[1])
	s.emitMove(base+2, argRegs[2])
	s.emit(bytecode.OpSEND, uint32(base), s.sym(subMethodName(full)), 2)
	if ctx == contextScalar {
		c.emitModuleCall(s, "list_scalar", []int{base}, dst)
	} else {
		s.emitMove(dst, base)
	}
}

func (c *Compiler) compileAnonymousSub(s *scope, e *syntax.AnonymousSubExpr, dst int) {
	child := newSubScope(c, s, s.packageName, true)
	child.localScopes[0]["@::_"] = 1
	child.emit(bytecode.OpENTER, uint32(2)<<18)
	result := child.alloc(1)
	c.compileBodyValue(child, e.Body, contextList, result)
	copy := child.alloc(1)
	c.emitModuleCall(child, "av_copy_values", []int{result}, copy)
	child.emit(bytecode.OpRETURN, uint32(copy))
	child.emit(bytecode.OpSTOP)
	if err := child.finish(); err != nil {
		c.failNode(e, "%v", err)
		return
	}
	index := s.irep.AddChild(child.irep)
	s.emit(bytecode.OpLAMBDA, uint32(dst), uint32(index))
}

func (c *Compiler) returnScalarExpr(s *scope, e syntax.Expr) bool {
	if v, ok := e.(*syntax.VarExpr); ok {
		return v.Sigil == '$'
	}
	return c.scalarArgExpr(s, e)
}

func (c *Compiler) compileReturn(s *scope, st *syntax.ReturnStmt) {
	if s.kind != 1 {
		c.failNode(st, "return outside a subroutine")
		return
	}
	if st.Value != nil && c.returnScalarExpr(s, st.Value) {
		value := s.alloc(1)
		c.compileExpr(s, st.Value, contextScalar, value)
		if c.currentSub {
			pop := s.alloc(1)
			c.emitModuleCall(s, "pop_sub", nil, pop)
		}
		copy := s.alloc(1)
		c.emitModuleCall(s, "list_from_value", []int{value}, copy)
		s.emit(bytecode.OpRETURN, uint32(copy))
		return
	}
	value := s.alloc(1)
	if st.Value == nil {
		c.emitNewAV(s, value)
	} else {
		c.compileExpr(s, st.Value, contextList, value)
	}
	if c.currentSub {
		pop := s.alloc(1)
		c.emitModuleCall(s, "pop_sub", nil, pop)
	}
	copy := s.alloc(1)
	c.emitModuleCall(s, "av_copy_values", []int{value}, copy)
	s.emit(bytecode.OpRETURN, uint32(copy))
}

func (c *Compiler) compileCodeRefCall(s *scope, e *syntax.MethodCallExpr, ctx exprContext, dst int) {
	code := s.alloc(1)
	c.compileExpr(s, e.Receiver, contextScalar, code)
	args := s.alloc(1)
	c.compileArgsList(s, e.Args, args)
	want := s.alloc(1)
	switch ctx {
	case contextVoid:
		c.compileInteger(s, want, 0)
	case contextScalar:
		c.compileInteger(s, want, 1)
	default:
		c.compileInteger(s, want, 2)
	}
	c.emitModuleCall(s, "call", []int{code, args, want}, dst)
	if ctx == contextScalar {
		c.emitModuleCall(s, "list_scalar", []int{dst}, dst)
	}
}

func (c *Compiler) ensureGlobal(s *scope, v *syntax.VarExpr, dst int) {
	key := s.key(v)
	name, ok := c.fileGlobals[key]
	if !ok {
		c.failNode(v, "undeclared package variable %s", v.String())
		return
	}
	s.emit(bytecode.OpGETGV, uint32(dst), s.sym(name))
	end := s.asm.newLabel()
	s.asm.jmpIf(bytecode.OpJMPIF, dst, end)
	created := s.alloc(1)
	switch v.Sigil {
	case '$':
		c.emitNewCell(s, created, -1)
	case '@':
		c.emitNewAV(s, created)
	case '%':
		c.emitNewHV(s, created)
	}
	s.emit(bytecode.OpSETGV, uint32(created), s.sym(name))
	s.emitMove(dst, created)
	s.asm.bind(end)
}

func (c *Compiler) compileGlobalVar(s *scope, v *syntax.VarExpr, ctx exprContext, dst int) {
	value := s.alloc(1)
	c.ensureGlobal(s, v, value)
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
	}
}

func (c *Compiler) compileGlobalWrite(s *scope, v *syntax.VarExpr, value int) {
	cell := s.alloc(1)
	c.ensureGlobal(s, v, cell)
	discard := s.alloc(1)
	c.emitMethodCall(s, cell, "set", []int{value}, discard)
}
