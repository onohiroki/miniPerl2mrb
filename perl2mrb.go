// Package perl2mrb compiles miniPerl source to mruby 4.0.0 bytecode.
package perl2mrb

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/miniperl2mrb/internal/compiler"
	"github.com/onohiroki/miniperl2mrb/internal/syntax"
)

const (
	Version = "0.1.0-dev"
	Target  = "mruby 4.0.0 / RITE 04.00"
	Grammar = "miniPerl 0.1"
)

//go:embed runtime/perl/perllib.mrb
var embeddedRuntime []byte

type Options struct {
	FilePath    string
	DebugInfo   bool
	Runtime     []byte
	ModulePaths []string
	Env         map[string]string
}

func Check(filename string, src []byte) error {
	_, err := syntax.Parse(src, filename)
	return err
}

func Compile(ctx context.Context, src []byte, opts Options) (*bytecode.Irep, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	program, err := syntax.Parse(src, opts.FilePath)
	if err != nil {
		return nil, err
	}
	runtime := opts.Runtime
	if len(runtime) == 0 {
		runtime = embeddedRuntime
	}
	irep, err := compiler.Compile(ctx, program, opts.FilePath, compiler.Options{
		DebugInfo:   opts.DebugInfo,
		Runtime:     runtime,
		ModulePaths: opts.ModulePaths,
		Env:         opts.Env,
	})
	if err != nil {
		return nil, err
	}
	if irep == nil {
		return nil, fmt.Errorf("perl2mrb: compiler returned nil irep")
	}
	return irep, nil
}
