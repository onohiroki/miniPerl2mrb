package perl2mrb

import (
	"bytes"
	"context"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/onohiroki/go-mrbc/bytecode"
)

func testSectionIDs(data []byte) []string {
	var ids []string
	pos := 20
	total := int(binary.BigEndian.Uint32(data[8:12]))
	for pos < total {
		id := string(data[pos : pos+4])
		size := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		ids = append(ids, id)
		pos += size
		if id == "END\x00" {
			break
		}
	}
	return ids
}

func TestCompileBytesMetadata(t *testing.T) {
	ctx := context.Background()
	src := []byte("sub add { my ($a, $b) = @_; return $a + $b; }\nprint add(2, 3), \"\\n\";\n")
	data, err := CompileBytes(ctx, src, Options{FilePath: "meta.pl"})
	if err != nil {
		t.Fatalf("CompileBytes: %v", err)
	}
	if got := string(data[0:4]); got != "RITE" {
		t.Fatalf("identifier = %q", got)
	}
	if got := string(data[4:8]); got != "0400" {
		t.Fatalf("version = %q", got)
	}
	if got := string(data[12:16]); got != "PERL" {
		t.Errorf("compiler name = %q, want PERL", got)
	}
	if got := string(data[16:20]); got != "0000" {
		t.Errorf("compiler version field = %q, want 0000", got)
	}
	meta, found, err := ReadMetadata(data)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}
	if !found {
		t.Fatal("META section not found")
	}
	if meta.Format != bytecode.MetadataFormat || meta.Language != "perl" ||
		meta.Compiler != "miniperl2mrb" || meta.CompilerVersion != Version ||
		meta.Module != "" {
		t.Errorf("metadata = %+v", meta)
	}
	if !meta.RequiresRuntime(RuntimePerllib) || !meta.EmbedsRuntime(RuntimePerllib) {
		t.Errorf("requires=%v embedded=%v", meta.Requires, meta.Embedded)
	}
	if _, err := bytecode.ReadBinary(data); err != nil {
		t.Fatalf("ReadBinary: %v", err)
	}
}

func TestDumpBinarySectionOrderAndOptions(t *testing.T) {
	ctx := context.Background()
	irep, err := Compile(ctx, []byte("my $x = 1;\nprint $x, \"\\n\";\n"), Options{FilePath: "order.pl"})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := DumpBinary(irep, DumpOptions{DebugInfo: true})
	if err != nil {
		t.Fatal(err)
	}
	ids := testSectionIDs(plain)
	joined := strings.Join(ids, ",")
	if !strings.HasPrefix(joined, "IREP") || !strings.HasSuffix(joined, ",META,END\x00") {
		t.Fatalf("sections = %v", ids)
	}
	if !strings.Contains(joined, "DBG\x00") {
		t.Fatalf("debug section missing: %v", ids)
	}
	meta, found, err := ReadMetadata(plain)
	if err != nil || !found {
		t.Fatalf("ReadMetadata: found=%v err=%v", found, err)
	}
	if !meta.RequiresRuntime(RuntimePerllib) || meta.EmbedsRuntime(RuntimePerllib) {
		t.Errorf("plain DumpBinary metadata = %+v", meta)
	}

	embedded, err := DumpBinary(irep, DumpOptions{RuntimeEmbedded: true})
	if err != nil {
		t.Fatal(err)
	}
	meta, found, err = ReadMetadata(embedded)
	if err != nil || !found || !meta.EmbedsRuntime(RuntimePerllib) {
		t.Fatalf("embedded metadata = %+v found=%v err=%v", meta, found, err)
	}
}

func TestReadMetadataAbsentForPlainRITE(t *testing.T) {
	ctx := context.Background()
	irep, err := Compile(ctx, []byte("print \"x\\n\";\n"), Options{FilePath: "plain.pl"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := bytecode.DumpBinary(irep)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data[12:16]); got != "HSMK" {
		t.Fatalf("plain compiler name = %q, want HSMK", got)
	}
	if _, found, err := ReadMetadata(data); err != nil || found {
		t.Fatalf("ReadMetadata found=%v err=%v, want false nil", found, err)
	}
	if _, _, err := ReadMetadata(data[:10]); err == nil {
		t.Fatal("ReadMetadata succeeded on truncated binary")
	}
}

func TestMetadataDoesNotChangeExecution(t *testing.T) {
	ctx := context.Background()
	src := []byte("print \"ok\\n\";\n")
	plainIrep, err := Compile(ctx, src, Options{FilePath: "same.pl"})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := bytecode.DumpBinary(plainIrep)
	if err != nil {
		t.Fatal(err)
	}
	stamped, err := CompileBytes(ctx, src, Options{FilePath: "same.pl"})
	if err != nil {
		t.Fatal(err)
	}
	// Everything before META is identical except header compiler name/size.
	metaPos := bytes.Index(stamped, []byte("META"))
	if metaPos < 20 {
		t.Fatal("META section not found")
	}
	if !bytes.Equal(stamped[20:metaPos], plain[20:len(plain)-8]) {
		t.Fatal("sections before META changed")
	}
	if !bytes.HasSuffix(stamped, []byte("END\x00\x00\x00\x00\x08")) {
		t.Fatal("stamped binary does not end with END section")
	}
}
