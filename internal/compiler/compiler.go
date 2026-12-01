// Package compiler lowers the miniPerl AST to mruby 4.0.0 bytecode.
package compiler

import (
	"context"
	"fmt"
	"math"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

type Options struct {
	DebugInfo bool
	Runtime   []byte
}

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

type Compiler struct {
	file        string
	opts        Options
	err         error
	subs        map[string]*syntax.SubStmt
	subOrder    []string
	fileGlobals map[string]string
	nextRangeID int64
}

func Compile(ctx context.Context, program *syntax.Program, file string, opts Options) (*bytecode.Irep, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if program == nil {
		return nil, fmt.Errorf("compiler: nil program")
	}
	c := &Compiler{
		file:        file,
		opts:        opts,
		subs:        make(map[string]*syntax.SubStmt),
		fileGlobals: make(map[string]string),
	}
	c.collectProgram(program.Body, "main", true)
	top := newScope(c)

	if len(opts.Runtime) > 0 {
		runtimeIrep, err := bytecode.ReadBinary(opts.Runtime)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid runtime bytecode: %w", file, err)
		}
		index := top.irep.AddChild(runtimeIrep)
		base := top.alloc(1)
		top.emit(bytecode.OpGETCONST, uint32(base), top.sym("Object"))
		top.emit(bytecode.OpEXEC, uint32(base), uint32(index))
	}

	c.initSpecials(top)
	for _, name := range c.subOrder {
		c.compileSubDefinition(top, c.subs[name])
		if c.err != nil {
			return nil, c.err
		}
	}
	for _, st := range program.Body {
		c.compileStmt(top, st)
		if c.err != nil {
			return nil, c.err
		}
	}
	dst := top.alloc(1)
	top.emit(bytecode.OpLOADNIL, uint32(dst))
	top.emit(bytecode.OpRETURN, uint32(dst))
	top.emit(bytecode.OpSTOP)
	if err := top.finish(); err != nil {
		return nil, c.errorAt(syntax.Pos{}, "%v", err)
	}
	return top.irep, nil
}

func (c *Compiler) initSpecials(s *scope) {
	for _, name := range []string{"$_", "$@"} {
		v := &syntax.VarExpr{Sigil: '$', Name: name[1:]}
		slot, err := s.defineLocal(s.key(v), name)
		if err != nil {
			c.errorAt(syntax.Pos{}, "%v", err)
			return
		}
		c.emitNewCell(s, slot, -1)
	}
	v := &syntax.VarExpr{Sigil: '@', Name: "_"}
	slot, err := s.defineLocal(s.key(v), "@_")
	if err != nil {
		c.errorAt(syntax.Pos{}, "%v", err)
		return
	}
	c.emitNewAV(s, slot)

	argv := &syntax.VarExpr{Sigil: '@', Name: "ARGV"}
	argvSlot, err := s.defineLocal(s.key(argv), "@ARGV")
	if err != nil {
		c.errorAt(syntax.Pos{}, "%v", err)
		return
	}
	s.emit(bytecode.OpGETCONST, uint32(argvSlot), s.sym("ARGV"))
	c.emitModuleCall(s, "new_av", []int{argvSlot}, argvSlot)
}

func (c *Compiler) errorAt(pos syntax.Pos, format string, args ...any) error {
	if c.err != nil {
		return c.err
	}
	line, col := pos.Line, pos.Col
	if line <= 0 {
		line, col = 1, 0
	}
	c.err = &Error{File: c.file, Line: line, Column: col, Msg: fmt.Sprintf(format, args...)}
	return c.err
}

func (c *Compiler) fail(pos syntax.Pos, format string, args ...any) {
	if c.err == nil {
		c.errorAt(pos, format, args...)
	}
}

func (c *Compiler) failNode(n syntax.Node, format string, args ...any) {
	if n == nil {
		c.fail(syntax.Pos{}, format, args...)
		return
	}
	c.fail(n.Pos(), format, args...)
}

func (c *Compiler) emitModuleCall(s *scope, method string, args []int, dst int) {
	base := s.alloc(1 + len(args))
	s.emit(bytecode.OpGETCONST, uint32(base), s.sym("P"))
	for i, arg := range args {
		s.emitMove(base+1+i, arg)
	}
	s.emit(bytecode.OpSEND, uint32(base), s.sym(method), uint32(len(args)))
	s.emitMove(dst, base)
}

func (c *Compiler) emitMethodCall(s *scope, recv int, method string, args []int, dst int) {
	base := s.alloc(1 + len(args))
	s.emitMove(base, recv)
	for i, arg := range args {
		s.emitMove(base+1+i, arg)
	}
	s.emit(bytecode.OpSEND, uint32(base), s.sym(method), uint32(len(args)))
	s.emitMove(dst, base)
}

func (c *Compiler) emitTruthy(s *scope, value, dst int) {
	c.emitModuleCall(s, "truthy", []int{value}, dst)
}

func (c *Compiler) compileStringLiteral(s *scope, dst int, value string) {
	index := s.irep.PoolIndex(bytecode.StringEntry(value))
	s.emit(bytecode.OpSTRING, uint32(dst), uint32(index))
}

func (c *Compiler) compileInteger(s *scope, dst int, value int64) {
	if value >= math.MinInt32 && value <= math.MaxInt32 {
		s.emit(bytecode.OpLOADI32, uint32(dst), uint32(value)>>16, uint32(value)&0xffff)
		return
	}
	index := s.irep.PoolIndex(bytecode.IntEntry(value))
	s.emit(bytecode.OpLOADL, uint32(dst), uint32(index))
}

func (c *Compiler) compileFloat(s *scope, dst int, value float64) {
	index := s.irep.PoolIndex(bytecode.FloatEntry(value))
	s.emit(bytecode.OpLOADL, uint32(dst), uint32(index))
}

func (c *Compiler) emitNewCell(s *scope, dst int, value int) {
	if value >= 0 {
		c.emitModuleCall(s, "new_cell", []int{value}, dst)
		return
	}
	s.emit(bytecode.OpLOADNIL, uint32(dst))
	c.emitModuleCall(s, "new_cell", []int{dst}, dst)
}

func (c *Compiler) emitNewAV(s *scope, dst int) {
	c.emitModuleCall(s, "new_av", nil, dst)
}

func (c *Compiler) emitNewHV(s *scope, dst int) {
	c.emitModuleCall(s, "new_hv", nil, dst)
}

func (c *Compiler) compileStmt(s *scope, st syntax.Stmt) {
	if c.err != nil || st == nil {
		return
	}
	baseSP := s.sp
	defer func() {
		if s.nlocals > baseSP {
			s.sp = s.nlocals
		} else {
			s.sp = baseSP
		}
	}()
	s.markLine(st.Pos())
	switch n := st.(type) {
	case *syntax.ExprStmt:
		c.compileExpr(s, n.X, contextVoid, -1)
	case *syntax.MyStmt:
		c.compileMy(s, n)
	case *syntax.OurStmt:
		c.compileOur(s, n)
	case *syntax.UseStmt:
		c.compileUse(s, n)
	case *syntax.IfStmt:
		c.compileIf(s, n)
	case *syntax.WhileStmt:
		c.compileWhile(s, n)
	case *syntax.ForStmt:
		c.compileFor(s, n)
	case *syntax.ForeachStmt:
		c.compileForeach(s, n)
	case *syntax.JumpStmt:
		c.compileJump(s, n)
	case *syntax.BlockStmt:
		savedPkg := s.packageName
		savedN, savedSP := s.nlocals, s.sp
		s.pushLocals()
		for _, child := range n.Body {
			c.compileStmt(s, child)
		}
		s.popLocals(savedN, savedSP)
		s.packageName = savedPkg
	case *syntax.DoStmt:
		c.compileDo(s, n)
	case *syntax.PackageStmt:
		s.packageName = n.Name
	case *syntax.ReturnStmt:
		c.compileReturn(s, n)
	case *syntax.SubStmt:
		// Named subroutines are hoisted before top-level execution.
	case *syntax.EvalStmt:
		tmp := s.alloc(1)
		c.compileEvalBody(s, n.Body, contextVoid, tmp, n)
	case *syntax.BeginStmt:
		for _, child := range n.Body {
			c.compileStmt(s, child)
		}
	default:
		c.failNode(n, "unsupported statement %T", st)
	}
}
