package perl2mrb

import (
	"context"
	"fmt"

	"github.com/onohiroki/go-mrbc/bytecode"
)

const (
	// CompilerName is written to the RITE binary header compiler-name field.
	CompilerName = "PERL"

	// RuntimePerllib is the runtime requirement name recorded in META metadata
	// for miniPerl programs.
	RuntimePerllib = "perllib"
)

// DumpOptions controls RITE serialization and metadata emitted by DumpBinary.
type DumpOptions struct {
	// DebugInfo emits the DBG section with miniPerl source lines.
	DebugInfo bool

	// RuntimeEmbedded records that the bytecode includes the miniPerl runtime.
	RuntimeEmbedded bool
}

// Metadata is the decoded contents of a RITE META section.
type Metadata = bytecode.Metadata

// CompileBytes parses src, lowers it to an mruby irep, and serializes it as a
// RITE 04.00 binary stamped with miniPerl2mrb's compiler name and META
// metadata. Compile always embeds a runtime, so embedded=perllib is recorded.
func CompileBytes(ctx context.Context, src []byte, opts Options) ([]byte, error) {
	irep, err := Compile(ctx, src, opts)
	if err != nil {
		return nil, err
	}
	return DumpBinary(irep, DumpOptions{
		DebugInfo:       opts.DebugInfo,
		RuntimeEmbedded: true,
	})
}

// DumpBinary serializes irep as a RITE 04.00 binary stamped with miniPerl2mrb's
// compiler name (PERL) and a META section describing the language and runtime
// requirements. The META section sits after IREP/DBG/LVAR and before END.
func DumpBinary(irep *bytecode.Irep, opts DumpOptions) ([]byte, error) {
	entries := []bytecode.MetadataEntry{
		{Key: "language", Value: "perl"},
		{Key: "compiler", Value: "miniperl2mrb"},
		{Key: "compiler_version", Value: Version},
		{Key: "requires", Value: RuntimePerllib},
	}
	if opts.RuntimeEmbedded {
		entries = append(entries, bytecode.MetadataEntry{Key: "embedded", Value: RuntimePerllib})
	}
	payload, err := bytecode.EncodeMetadata(entries)
	if err != nil {
		return nil, fmt.Errorf("perl2mrb: %w", err)
	}
	return bytecode.DumpBinaryWithOptions(irep, bytecode.DumpOptions{
		DebugInfo:    opts.DebugInfo,
		CompilerName: CompilerName,
		Metadata:     payload,
	})
}

// ReadMetadata returns the metadata recorded in a RITE 04.00 binary's META
// section without decoding or executing its ireps. found is false for
// binaries without a META section.
func ReadMetadata(data []byte) (meta Metadata, found bool, err error) {
	payload, found, err := bytecode.ReadMetadata(data)
	if err != nil {
		return Metadata{}, false, fmt.Errorf("perl2mrb: %w", err)
	}
	if !found {
		return Metadata{}, false, nil
	}
	meta, err = bytecode.ParseMetadata(payload)
	if err != nil {
		return Metadata{}, false, fmt.Errorf("perl2mrb: %w", err)
	}
	return meta, true, nil
}
