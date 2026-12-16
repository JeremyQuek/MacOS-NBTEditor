package nbt

import (
	"bytes"
	"encoding/hex"
	"flag"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the files in testdata/")

// The "hello world" example from the original NBT specification.
const helloWorldHex = "0a000b68656c6c6f20776f726c640800046e616d65000942616e616e72616d6100"

func TestDecodeSpecExample(t *testing.T) {
	raw, _ := hex.DecodeString(helloWorldHex)
	name, root, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if name != "hello world" {
		t.Fatalf("root name = %q", name)
	}
	c := root.(*Compound)
	if got := c.Get("name"); got != String("Bananrama") {
		t.Fatalf("name = %v", got)
	}
	out, err := Encode(name, root)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, raw) {
		t.Fatalf("re-encoded bytes differ:\n got %x\nwant %x", out, raw)
	}
}

// allTypes builds a compound holding every value type plus awkward cases.
func allTypes() *Compound {
	nested := &Compound{Entries: []Entry{
		{"z-first", Byte(1)},
		{"a-second", Byte(2)}, // order must survive, not be sorted
	}}
	return &Compound{Entries: []Entry{
		{"byte", Byte(-128)},
		{"short", Short(math.MaxInt16)},
		{"int", Int(math.MinInt32)},
		{"long", Long(math.MaxInt64)},
		{"float", Float(3.14159)},
		{"floatNaN", Float(math.Float32frombits(0x7fc00001))},
		{"double", Double(-0.1)},
		{"doubleNegZero", Double(math.Copysign(0, -1))},
		{"byteArray", ByteArray{-1, 0, 1, 127}},
		{"string", String("plain")},
		{"stringUnicode", String("héllo ✓ 🌍 \x00 nul")},
		{"stringEmpty", String("")},
		{"listEmpty", &List{Elem: TypeEnd}},
		{"listEmptyTyped", &List{Elem: TypeCompound}},
		{"listInts", &List{Elem: TypeInt, Items: []Tag{Int(1), Int(2), Int(3)}}},
		{"listOfLists", &List{Elem: TypeList, Items: []Tag{
			&List{Elem: TypeString, Items: []Tag{String("a")}},
			&List{Elem: TypeEnd},
		}}},
		{"compound", nested},
		{"intArray", IntArray{math.MinInt32, 0, math.MaxInt32}},
		{"longArray", LongArray{math.MinInt64, 0, math.MaxInt64}},
		{"", String("empty name")},
	}}
}

func TestRoundTripAllTypes(t *testing.T) {
	raw, err := Encode("root", allTypes())
	if err != nil {
		t.Fatal(err)
	}
	name, root, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Encode(name, root)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, again) {
		t.Fatal("round trip changed the bytes")
	}
	c := root.(*Compound)
	if bits := math.Float32bits(float32(c.Get("floatNaN").(Float))); bits != 0x7fc00001 {
		t.Errorf("NaN payload changed: %#x", bits)
	}
	if c.Get("stringUnicode") != String("héllo ✓ 🌍 \x00 nul") {
		t.Errorf("unicode string changed: %q", c.Get("stringUnicode"))
	}
	if got := c.Get("compound").(*Compound).Entries[0].Name; got != "z-first" {
		t.Errorf("compound order changed, first entry is %q", got)
	}
}

func TestModifiedUTF8(t *testing.T) {
	cases := map[string]string{
		"\x00":     "c080",
		"é":        "c3a9",
		"✓":        "e29c93",
		"🌍":        "eda0bcedbc8d", // surrogate pair, 3 bytes each
		"abc\x00d": "616263c08064",
	}
	for s, wantHex := range cases {
		got := hex.EncodeToString(encodeMUTF8(s))
		if got != wantHex {
			t.Errorf("encode %q = %s, want %s", s, got, wantHex)
		}
		b, _ := hex.DecodeString(wantHex)
		back, err := decodeMUTF8(b)
		if err != nil || back != s {
			t.Errorf("decode %s = %q, %v", wantHex, back, err)
		}
	}
	for _, bad := range []string{"00", "c0", "ff", "eda0bd"} {
		b, _ := hex.DecodeString(bad)
		if _, err := decodeMUTF8(b); err == nil {
			t.Errorf("decode %s: expected error", bad)
		}
	}
}

func TestCompressionDetected(t *testing.T) {
	raw, _ := Encode("", allTypes())
	for _, c := range []Compression{None, Gzip, Zlib} {
		data, err := Compress(raw, c)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := ReadFile(data)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if doc.Compression != c {
			t.Errorf("detected %s, want %s", doc.Compression, c)
		}
	}
}

func TestCorruptInputErrors(t *testing.T) {
	raw, _ := Encode("", allTypes())
	for n := 0; n < len(raw); n++ {
		if _, _, err := Decode(raw[:n]); err == nil {
			t.Fatalf("truncated to %d bytes: expected error", n)
		}
	}
	if _, _, err := Decode(append(raw, 0)); err == nil {
		t.Fatal("trailing byte: expected error")
	}
	// A huge array length must fail fast, not allocate.
	huge, _ := hex.DecodeString("0a0000" + "0b0001" + "61" + "7fffffff")
	if _, _, err := Decode(huge); err == nil {
		t.Fatal("huge length: expected error")
	}
}

func TestFormatFloat(t *testing.T) {
	cases := map[Tag]string{
		Double(5.9999968e+07): "59999968",
		Float(5.9999968e+07):  "59999970",
		Double(0.2):           "0.2",
		Double(1e-7):          "1e-07",
		Double(1e300):         "1e+300",
		Float(3.14159):        "3.14159",
	}
	for v, want := range cases {
		got := Format(v)
		if got != want {
			t.Errorf("Format(%v) = %q, want %q", v, got, want)
		}
		back, err := Parse(v.Type(), got)
		if err != nil || back != v {
			t.Errorf("Parse(%q) = %v, %v; want %v", got, back, err, v)
		}
	}
}

func TestEdits(t *testing.T) {
	var root Tag = allTypes()
	p := func(segs ...any) Path {
		path, err := PathFromJSON(segs)
		if err != nil {
			t.Fatal(err)
		}
		return path
	}

	if _, err := SetValue(&root, p("byte"), "200"); err == nil {
		t.Error("byte 200: expected range error")
	}
	if changed, err := SetValue(&root, p("int"), "42"); err != nil || !changed {
		t.Fatalf("set int: %v %v", changed, err)
	}
	if changed, _ := SetValue(&root, p("floatNaN"), "NaN"); changed {
		t.Error("setting NaN to the same text should not change it")
	}
	if _, err := SetValue(&root, p("intArray", float64(1)), "7"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetValue(&root, p("listOfLists", float64(0), float64(0)), "b"); err != nil {
		t.Fatal(err)
	}
	if err := Rename(&root, p("short"), "long"); err == nil {
		t.Error("rename onto existing name: expected error")
	}
	if err := Rename(&root, p("short"), "shorty"); err != nil {
		t.Fatal(err)
	}
	if err := Delete(&root, p("longArray", float64(0))); err != nil {
		t.Fatal(err)
	}
	if _, err := Add(&root, p("listInts"), "", TypeString); err == nil {
		t.Error("add String to Int list: expected error")
	}
	if np, err := Add(&root, p("listEmpty"), "", TypeDouble); err != nil || np.String() != "listEmpty[0]" {
		t.Fatalf("add to empty list: %v %v", np, err)
	}
	if _, err := Add(&root, p("compound"), "new", TypeLongArray); err != nil {
		t.Fatal(err)
	}
	if err := Delete(&root, p("compound", "z-first")); err != nil {
		t.Fatal(err)
	}

	c := root.(*Compound)
	checks := map[string]bool{
		"int":         c.Get("int") == Int(42),
		"intArray":    c.Get("intArray").(IntArray)[1] == 7,
		"nested list": c.Get("listOfLists").(*List).Items[0].(*List).Items[0] == String("b"),
		"renamed":     c.Get("shorty") != nil && c.Get("short") == nil,
		"longArray":   len(c.Get("longArray").(LongArray)) == 2,
		"listEmpty":   c.Get("listEmpty").(*List).Elem == TypeDouble,
		"compound":    c.Get("compound").(*Compound).Entries[0].Name == "a-second",
	}
	for name, ok := range checks {
		if !ok {
			t.Errorf("edit check failed: %s", name)
		}
	}
	if _, err := Encode("", root); err != nil {
		t.Fatalf("edited tree no longer encodes: %v", err)
	}
}

// TestFixtures round-trips the committed files in testdata/.
// Regenerate them with: go test ./internal/nbt -run TestFixtures -update
func TestFixtures(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata")
	if *update {
		raw, _ := Encode("", allTypes())
		for name, c := range map[string]Compression{
			"all_types_gzip.dat": Gzip, "all_types_zlib.dat": Zlib, "all_types_raw.dat": None,
		} {
			data, _ := Compress(raw, c)
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		hello, _ := hex.DecodeString(helloWorldHex)
		gz, _ := Compress(hello, Gzip)
		if err := os.WriteFile(filepath.Join(dir, "hello_world.dat"), gz, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	roundTripDir(t, dir)
}

// TestRealFiles round-trips every .dat file under $NBT_ROUNDTRIP_DIR,
// for example a Minecraft saves folder. Files are only read.
func TestRealFiles(t *testing.T) {
	dir := os.Getenv("NBT_ROUNDTRIP_DIR")
	if dir == "" {
		t.Skip("set NBT_ROUNDTRIP_DIR to round-trip real files")
	}
	roundTripDir(t, dir)
}

func roundTripDir(t *testing.T, dir string) {
	t.Helper()
	count := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".dat") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		raw, _, err := Decompress(data)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		name, root, err := Decode(raw)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		out, err := Encode(name, root)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		if !bytes.Equal(out, raw) {
			t.Errorf("%s: round trip changed the uncompressed bytes", path)
		}
		count++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatalf("no .dat files found in %s", dir)
	}
	t.Logf("%d files round-tripped", count)
}
