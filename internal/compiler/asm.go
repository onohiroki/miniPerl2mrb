package compiler

import (
	"fmt"

	"github.com/onohiroki/go-mrbc/bytecode"
)

type label int

type fixup struct {
	pos   int
	base  int
	label label
}

type assembler struct {
	code   []byte
	labels map[label]int
	fixups []fixup
	next   label
	err    error
}

func newAssembler() *assembler {
	return &assembler{labels: make(map[label]int)}
}

func (a *assembler) emit(op bytecode.Opcode, operands ...uint32) {
	if a.err != nil {
		return
	}
	code, err := bytecode.EncodeInstruction(a.code, op, operands...)
	if err != nil {
		a.err = err
		return
	}
	a.code = code
}

func (a *assembler) newLabel() label {
	l := a.next
	a.next++
	return l
}

func (a *assembler) bind(l label) {
	if a.err != nil {
		return
	}
	if _, ok := a.labels[l]; ok {
		a.err = fmt.Errorf("label %d bound twice", l)
		return
	}
	a.labels[l] = len(a.code)
}

func (a *assembler) jmp(l label)   { a.jmpOp(bytecode.OpJMP, l) }
func (a *assembler) jmpuw(l label) { a.jmpOp(bytecode.OpJMPUW, l) }
func (a *assembler) jmpIf(op bytecode.Opcode, reg int, l label) {
	if a.err != nil {
		return
	}
	start := len(a.code)
	a.emit(op, uint32(reg), 0)
	off := 0
	if start < len(a.code) {
		switch bytecode.Opcode(a.code[start]) {
		case bytecode.OpEXT1, bytecode.OpEXT3:
			off = 2
		}
	}
	a.fixups = append(a.fixups, fixup{pos: start + 2 + off, base: start + 4 + off, label: l})
}

func (a *assembler) jmpOp(op bytecode.Opcode, l label) {
	if a.err != nil {
		return
	}
	start := len(a.code)
	a.emit(op, 0)
	a.fixups = append(a.fixups, fixup{pos: start + 1, base: start + 3, label: l})
}

func (a *assembler) patch() error {
	if a.err != nil {
		return a.err
	}
	for _, f := range a.fixups {
		target, ok := a.labels[f.label]
		if !ok {
			return fmt.Errorf("unbound label %d", f.label)
		}
		delta := target - f.base
		if delta < -32768 || delta > 32767 {
			return fmt.Errorf("jump out of range (%d bytes)", delta)
		}
		a.code[f.pos] = byte(uint16(delta) >> 8)
		a.code[f.pos+1] = byte(delta)
	}
	return nil
}
