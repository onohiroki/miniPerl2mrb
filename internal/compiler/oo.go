package compiler

import "github.com/onohiroki/miniperl2mrb/internal/syntax"

func (c *Compiler) compileMethodCall(s *scope, e *syntax.MethodCallExpr, ctx exprContext, dst int) {
	recv := s.alloc(1)
	c.compileExpr(s, e.Receiver, contextScalar, recv)
	name := s.alloc(1)
	c.compileStringLiteral(s, name, e.Name)
	args := s.alloc(1)
	c.compileArgsList(s, e.Args, args)
	want := s.alloc(1)
	switch ctx {
	case contextVoid:
		c.compileInteger(s, want, 0)
	case contextList:
		c.compileInteger(s, want, 2)
	default:
		c.compileInteger(s, want, 1)
	}
	result := s.alloc(1)
	c.emitModuleCall(s, "dispatch", []int{recv, name, args, want}, result)
	if ctx == contextScalar || ctx == contextVoid {
		c.emitModuleCall(s, "list_scalar", []int{result}, dst)
	} else {
		s.emitMove(dst, result)
	}
}
