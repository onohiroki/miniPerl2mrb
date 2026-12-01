package compiler

import (
	"fmt"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

type loopInfo struct {
	label         string
	breakLabel    label
	continueLabel label
	redoLabel     label
}

type scope struct {
	c           *Compiler
	parent      *scope
	kind        int
	packageName string
	closure     bool
	wantSlot    int

	irep *bytecode.Irep
	asm  *assembler

	localScopes []map[string]int
	localNames  []string
	nlocals     int
	sp          int
	maxsp       int
	loops       []loopInfo
	lines       []bytecode.DebugLine
}

func newScope(c *Compiler) *scope {
	return &scope{
		c:           c,
		kind:        0,
		packageName: "main",
		wantSlot:    -1,
		irep:        &bytecode.Irep{},
		asm:         newAssembler(),
		localScopes: []map[string]int{{}},
		nlocals:     1,
		sp:          1,
		maxsp:       1,
		localNames:  []string{""},
	}
}

func newSubScope(c *Compiler, parent *scope, pkg string, closure bool) *scope {
	return &scope{
		c:           c,
		parent:      parent,
		kind:        1,
		packageName: pkg,
		closure:     closure,
		wantSlot:    2,
		irep:        &bytecode.Irep{},
		asm:         newAssembler(),
		localScopes: []map[string]int{{}},
		nlocals:     3,
		sp:          3,
		maxsp:       3,
		localNames:  []string{"", "@_", "want"},
	}
}

func (s *scope) key(v *syntax.VarExpr) string {
	if v.Sigil == '@' && v.Name == "_" {
		return "@::_"
	}
	pkg := v.Package
	if pkg == "" {
		pkg = s.packageName
	}
	return fmt.Sprintf("%c:%s:%s", v.Sigil, pkg, v.Name)
}

func (s *scope) lookupLocal(key string) (int, bool) {
	slot, _, ok := s.lookupLocalLevel(key)
	return slot, ok
}

// lookupLocalLevel returns -1 for a register in the current frame. Captured
// variables use mruby's upvar levels: 0 is the immediate enclosing frame.
func (s *scope) lookupLocalLevel(key string) (int, int, bool) {
	for i := len(s.localScopes) - 1; i >= 0; i-- {
		if slot, ok := s.localScopes[i][key]; ok {
			return slot, -1, true
		}
	}
	if !s.closure {
		return 0, 0, false
	}
	level := 0
	for cur := s.parent; cur != nil; cur = cur.parent {
		for i := len(cur.localScopes) - 1; i >= 0; i-- {
			if slot, ok := cur.localScopes[i][key]; ok {
				return slot, level, true
			}
		}
		level++
	}
	return 0, 0, false
}

func (s *scope) pushLocals() {
	s.localScopes = append(s.localScopes, make(map[string]int))
}

func (s *scope) popLocals(savedNlocals, savedSP int) {
	s.localScopes = s.localScopes[:len(s.localScopes)-1]
	s.nlocals = savedNlocals
	s.sp = savedSP
}

func (s *scope) defineLocal(key, name string) (int, error) {
	current := s.localScopes[len(s.localScopes)-1]
	if _, ok := current[key]; ok {
		return 0, fmt.Errorf("duplicate local %s", name)
	}
	slot := s.nlocals
	if s.sp > slot {
		slot = s.sp
	}
	s.nlocals = slot + 1
	s.sp = s.nlocals
	if s.sp > s.maxsp {
		s.maxsp = s.sp
	}
	s.localScopes[len(s.localScopes)-1][key] = slot
	for len(s.localNames) <= slot {
		s.localNames = append(s.localNames, "")
	}
	s.localNames[slot] = name
	return slot, nil
}

func (s *scope) alloc(n int) int {
	base := s.sp
	s.sp += n
	if s.sp > s.maxsp {
		s.maxsp = s.sp
	}
	return base
}

func (s *scope) emit(op bytecode.Opcode, operands ...uint32) {
	s.asm.emit(op, operands...)
}

func (s *scope) emitMove(dst, src int) {
	if dst != src {
		s.emit(bytecode.OpMOVE, uint32(dst), uint32(src))
	}
}

func (s *scope) sym(name string) uint32 { return uint32(s.irep.SymbolIndex(name)) }

func (s *scope) markLine(pos syntax.Pos) {
	if !s.c.opts.DebugInfo || pos.Line <= 0 {
		return
	}
	offset := int32(len(s.asm.code))
	if len(s.lines) > 0 && s.lines[len(s.lines)-1].Offset == offset {
		s.lines[len(s.lines)-1].Line = int32(pos.Line)
		return
	}
	s.lines = append(s.lines, bytecode.DebugLine{Offset: offset, Line: int32(pos.Line)})
}

func (s *scope) finish() error {
	if err := s.asm.patch(); err != nil {
		return err
	}
	s.irep.Code = s.asm.code
	s.irep.Nlocals = uint16(s.nlocals)
	s.irep.Nregs = uint16(s.maxsp)
	s.irep.LocalNames = s.localNames
	if s.c.opts.DebugInfo {
		s.irep.Filename = s.c.file
		s.irep.Lines = s.lines
	}
	return nil
}
