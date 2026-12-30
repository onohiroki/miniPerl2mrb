// Package compiler lowers the miniPerl AST to mruby 4.1.1 bytecode.
package compiler

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

type Options struct {
	DebugInfo   bool
	Runtime     []byte
	RuntimeIrep *bytecode.Irep
	ModulePaths []string
	Env         map[string]string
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
	file         string
	baseDir      string
	opts         Options
	err          error
	subs         map[string]*syntax.SubStmt
	subOrder     []string
	compiledSubs map[string]bool
	fileGlobals  map[string]string
	nextRangeID  int64
	libPaths     []string
	loaded       map[string]bool
	currentSub   bool
}

func Compile(ctx context.Context, program *syntax.Program, file string, opts Options) (*bytecode.Irep, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if program == nil {
		return nil, fmt.Errorf("compiler: nil program")
	}
	baseDir := "."
	if file != "" {
		dir := filepath.Dir(file)
		if dir != "" {
			baseDir = dir
		}
	}
	c := &Compiler{
		file:         file,
		baseDir:      baseDir,
		opts:         opts,
		subs:         make(map[string]*syntax.SubStmt),
		compiledSubs: make(map[string]bool),
		fileGlobals:  make(map[string]string),
		loaded:       make(map[string]bool),
		currentSub:   usesCurrentSub(program),
	}
	for _, p := range opts.ModulePaths {
		if p == "" {
			continue
		}
		if filepath.IsAbs(p) {
			c.libPaths = append(c.libPaths, p)
		} else {
			c.libPaths = append(c.libPaths, filepath.Clean(filepath.Join(baseDir, p)))
			c.libPaths = append(c.libPaths, filepath.Clean(p))
		}
	}
	c.collectProgram(program.Body, "main", true)
	top := newScope(c)

	runtimeIrep := opts.RuntimeIrep
	if runtimeIrep == nil && len(opts.Runtime) > 0 {
		var err error
		runtimeIrep, err = bytecode.ReadBinary(opts.Runtime)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid runtime bytecode: %w", file, err)
		}
	}
	if runtimeIrep != nil {
		index := top.irep.AddChild(runtimeIrep)
		base := top.alloc(1)
		top.emit(bytecode.OpGETCONST, uint32(base), top.sym("Object"))
		top.emit(bytecode.OpEXEC, uint32(base), uint32(index))
	}

	c.initSpecials(top)
	for _, name := range c.subOrder {
		if c.compiledSubs[name] {
			continue
		}
		c.compileSubDefinition(top, c.subs[name])
		c.compiledSubs[name] = true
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
		gv := globalName(s.key(v))
		c.fileGlobals[s.key(v)] = gv
		s.emit(bytecode.OpSETGV, uint32(slot), s.sym(gv))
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
	argvGV := globalName(s.key(argv))
	c.fileGlobals[s.key(argv)] = argvGV
	s.emit(bytecode.OpSETGV, uint32(argvSlot), s.sym(argvGV))
	tmp := s.alloc(1)
	c.emitModuleCall(s, "set_argv", []int{argvSlot}, tmp)

	for _, sv := range []struct {
		sigil byte
		name  string
	}{{'%', "ENV"}, {'@', "INC"}, {'%', "INC"}} {
		svExpr := &syntax.VarExpr{Sigil: sv.sigil, Name: sv.name}
		svSlot, err := s.defineLocal(s.key(svExpr), string(sv.sigil)+sv.name)
		if err != nil {
			c.errorAt(syntax.Pos{}, "%v", err)
			return
		}
		if sv.sigil == '@' {
			c.emitNewAV(s, svSlot)
		} else {
			c.emitNewHV(s, svSlot)
		}
		if sv.sigil == '%' && sv.name == "ENV" && len(c.opts.Env) > 0 {
			keys := make([]string, 0, len(c.opts.Env))
			for k := range c.opts.Env {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				keyReg := s.alloc(1)
				valReg := s.alloc(1)
				cellReg := s.alloc(1)
				c.compileStringLiteral(s, keyReg, k)
				c.compileStringLiteral(s, valReg, c.opts.Env[k])
				c.emitModuleCall(s, "hv_lcell", []int{svSlot, keyReg}, cellReg)
				c.emitMethodCall(s, cellReg, "set", []int{valReg}, -1)
			}
		}
		svGV := globalName(s.key(svExpr))
		c.fileGlobals[s.key(svExpr)] = svGV
		s.emit(bytecode.OpSETGV, uint32(svSlot), s.sym(svGV))
	}
}

func (c *Compiler) addLibPath(p string) {
	if p == "" {
		return
	}
	if filepath.IsAbs(p) {
		c.libPaths = append(c.libPaths, filepath.Clean(p))
		return
	}
	c.libPaths = append(c.libPaths, filepath.Clean(filepath.Join(c.baseDir, p)))
	c.libPaths = append(c.libPaths, filepath.Clean(p))
}

func (c *Compiler) moduleFile(name string) string {
	return strings.ReplaceAll(name, "::", "/") + ".pm"
}

func (c *Compiler) resolveModule(name string) (string, error) {
	rel := c.moduleFile(name)
	for _, base := range c.libPaths {
		path := filepath.Join(base, rel)
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return path, nil
		}
	}
	// also try cwd/baseDir
	path := filepath.Join(c.baseDir, rel)
	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		return path, nil
	}
	return "", fmt.Errorf("module %s not found", name)
}

func (c *Compiler) loadModule(s *scope, name string, node syntax.Node) error {
	if c.loaded[name] {
		return nil
	}
	path, err := c.resolveModule(name)
	if err != nil {
		return err
	}
	return c.loadFile(s, path, name, node)
}

func (c *Compiler) loadFile(s *scope, path string, moduleName string, node syntax.Node) error {
	key := path
	if abs, err := filepath.Abs(path); err == nil {
		key = abs
	}
	if c.loaded[key] || (moduleName != "" && c.loaded[moduleName]) {
		return nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		if moduleName != "" {
			return fmt.Errorf("module %s not found", moduleName)
		}
		return err
	}
	program, err := syntax.Parse(src, path)
	if err != nil {
		return err
	}
	if moduleName != "" {
		c.loaded[moduleName] = true
	}
	c.loaded[key] = true
	savedFile := c.file
	savedPkg := s.packageName
	c.file = path
	prevOrder := len(c.subOrder)
	c.collectProgram(program.Body, "main", false)
	for _, name := range c.subOrder[prevOrder:] {
		if c.compiledSubs[name] {
			continue
		}
		c.compileSubDefinition(s, c.subs[name])
		c.compiledSubs[name] = true
		if c.err != nil {
			s.packageName = savedPkg
			c.file = savedFile
			return c.err
		}
	}
	// also compile any subs collected earlier but not compiled (unlikely)
	for _, name := range c.subOrder {
		if c.compiledSubs[name] {
			continue
		}
		c.compileSubDefinition(s, c.subs[name])
		c.compiledSubs[name] = true
		if c.err != nil {
			s.packageName = savedPkg
			c.file = savedFile
			return c.err
		}
	}
	for _, st := range program.Body {
		c.compileStmt(s, st)
		if c.err != nil {
			s.packageName = savedPkg
			c.file = savedFile
			return c.err
		}
	}
	s.packageName = savedPkg
	c.file = savedFile
	return nil
}

func (c *Compiler) ensureJSONModule(s *scope, name string) {
	if c.loaded[name] {
		return
	}
	c.loaded[name] = true
	// JSON::PP/JSON runtime is provided by perllib
}

func (c *Compiler) ensureStubModule(s *scope, name string) {
	if c.loaded[name] {
		return
	}
	c.loaded[name] = true
	// stub modules implemented in runtime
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
	if dst >= 0 {
		s.emitMove(dst, base)
	}
}

func (c *Compiler) emitMethodCall(s *scope, recv int, method string, args []int, dst int) {
	base := s.alloc(1 + len(args))
	s.emitMove(base, recv)
	for i, arg := range args {
		s.emitMove(base+1+i, arg)
	}
	s.emit(bytecode.OpSEND, uint32(base), s.sym(method), uint32(len(args)))
	if dst >= 0 {
		s.emitMove(dst, base)
	}
}

func (c *Compiler) emitTruthy(s *scope, value, dst int) {
	c.emitModuleCall(s, "truthy", []int{value}, dst)
}

func comparisonPredicate(op string) string {
	switch op {
	case "==":
		return "eq_num_p"
	case "!=":
		return "ne_num_p"
	case "<":
		return "lt_num_p"
	case "<=":
		return "le_num_p"
	case ">":
		return "gt_num_p"
	case ">=":
		return "ge_num_p"
	case "eq":
		return "eq_str_p"
	case "ne":
		return "ne_str_p"
	case "lt":
		return "lt_str_p"
	case "le":
		return "le_str_p"
	case "gt":
		return "gt_str_p"
	case "ge":
		return "ge_str_p"
	}
	return ""
}

func (c *Compiler) emitCondition(s *scope, e syntax.Expr, dst int) {
	if bin, ok := e.(*syntax.BinaryExpr); ok {
		if method := comparisonPredicate(bin.Op); method != "" {
			left, right := s.alloc(1), s.alloc(1)
			c.compileExpr(s, bin.Left, contextScalar, left)
			c.compileExpr(s, bin.Right, contextScalar, right)
			c.emitModuleCall(s, method, []int{left, right}, dst)
			return
		}
	}
	value := s.alloc(1)
	c.compileExpr(s, e, contextScalar, value)
	c.emitTruthy(s, value, dst)
}

func isPlainScalarVar(v *syntax.VarExpr) bool {
	if v == nil || v.Sigil != '$' || v.Deref || v.Base != nil {
		return false
	}
	if isMatchVariable(v) || strings.HasPrefix(v.Name, "#") {
		return false
	}
	switch v.Name {
	case "0", "$", "?", "!", ".", "^O", "^X", "@":
		return false
	}
	return true
}

func (c *Compiler) simpleCellTarget(s *scope, e syntax.Expr) (int, bool) {
	v, ok := e.(*syntax.VarExpr)
	if !ok || !isPlainScalarVar(v) {
		return 0, false
	}
	key := s.key(v)
	if slot, level, ok := s.lookupLocalLevel(key); ok {
		if level < 0 {
			return slot, true
		}
		cell := s.alloc(1)
		s.emit(bytecode.OpGETUPVAR, uint32(cell), uint32(slot), uint32(level))
		return cell, true
	}
	if _, global := c.fileGlobals[key]; global {
		cell := s.alloc(1)
		c.ensureGlobal(s, v, cell)
		return cell, true
	}
	if v.Package != "" {
		c.fileGlobals[key] = globalName(key)
		cell := s.alloc(1)
		c.ensureGlobal(s, v, cell)
		return cell, true
	}
	return 0, false
}

func usesCurrentSub(program *syntax.Program) bool {
	if program == nil {
		return false
	}
	return valueUsesCurrentSub(reflect.ValueOf(program))
}

func valueUsesCurrentSub(v reflect.Value) bool {
	if !v.IsValid() {
		return false
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return false
		}
		if call, ok := v.Interface().(*syntax.CallExpr); ok && call.Name == "__SUB__" {
			return true
		}
		return valueUsesCurrentSub(v.Elem())
	case reflect.Interface:
		if v.IsNil() {
			return false
		}
		return valueUsesCurrentSub(v.Elem())
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if valueUsesCurrentSub(v.Field(i)) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if valueUsesCurrentSub(v.Index(i)) {
				return true
			}
		}
	}
	return false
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
