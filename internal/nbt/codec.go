package nbt

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

// Compression is how a file's NBT payload is wrapped.
type Compression int

const (
	None Compression = iota
	Gzip
	Zlib
)

func (c Compression) String() string {
	switch c {
	case Gzip:
		return "gzip"
	case Zlib:
		return "zlib"
	}
	return "none"
}

// maxDepth matches Minecraft's own nesting limit.
const maxDepth = 512

// Document is a whole NBT file: one named root tag.
type Document struct {
	Name        string
	Root        Tag
	Compression Compression
}

// Decompress detects the compression of data and returns the raw NBT bytes.
func Decompress(data []byte) ([]byte, Compression, error) {
	switch {
	case len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b:
		r, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, None, fmt.Errorf("nbt: gzip: %w", err)
		}
		raw, err := io.ReadAll(r)
		if err != nil {
			return nil, None, fmt.Errorf("nbt: gzip: %w", err)
		}
		return raw, Gzip, nil
	case len(data) >= 2 && data[0] == 0x78 && (uint16(data[0])<<8|uint16(data[1]))%31 == 0:
		r, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, None, fmt.Errorf("nbt: zlib: %w", err)
		}
		raw, err := io.ReadAll(r)
		if err != nil {
			return nil, None, fmt.Errorf("nbt: zlib: %w", err)
		}
		return raw, Zlib, nil
	}
	return data, None, nil
}

// Compress wraps raw NBT bytes with compression c.
func Compress(raw []byte, c Compression) ([]byte, error) {
	var buf bytes.Buffer
	var w io.WriteCloser
	switch c {
	case None:
		return raw, nil
	case Gzip:
		w = gzip.NewWriter(&buf)
	case Zlib:
		w = zlib.NewWriter(&buf)
	default:
		return nil, fmt.Errorf("nbt: unknown compression %d", c)
	}
	if _, err := w.Write(raw); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ReadFile parses a whole file, detecting its compression.
func ReadFile(data []byte) (*Document, error) {
	raw, comp, err := Decompress(data)
	if err != nil {
		return nil, err
	}
	name, root, err := Decode(raw)
	if err != nil {
		return nil, err
	}
	return &Document{Name: name, Root: root, Compression: comp}, nil
}

// WriteFile serializes d with its original compression.
func WriteFile(d *Document) ([]byte, error) {
	raw, err := Encode(d.Name, d.Root)
	if err != nil {
		return nil, err
	}
	return Compress(raw, d.Compression)
}

// Decode parses uncompressed NBT. All input must be consumed.
func Decode(raw []byte) (string, Tag, error) {
	d := &decoder{r: bytes.NewReader(raw)}
	t, err := d.byte()
	if err != nil {
		return "", nil, fmt.Errorf("nbt: empty file")
	}
	if !Type(t).Valid() {
		return "", nil, fmt.Errorf("nbt: root has invalid type %d", t)
	}
	name, err := d.string()
	if err != nil {
		return "", nil, err
	}
	root, err := d.payload(Type(t), 0)
	if err != nil {
		return "", nil, err
	}
	if d.r.Len() != 0 {
		return "", nil, fmt.Errorf("nbt: %d unexpected bytes after root tag", d.r.Len())
	}
	return name, root, nil
}

type decoder struct {
	r *bytes.Reader
}

var errTruncated = errors.New("nbt: file ends early")

func (d *decoder) read(n int) ([]byte, error) {
	if n < 0 || n > d.r.Len() {
		return nil, errTruncated
	}
	b := make([]byte, n)
	_, _ = io.ReadFull(d.r, b)
	return b, nil
}

func (d *decoder) byte() (byte, error) {
	b, err := d.r.ReadByte()
	if err != nil {
		return 0, errTruncated
	}
	return b, nil
}

func (d *decoder) u16() (uint16, error) {
	b, err := d.read(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(b), nil
}

func (d *decoder) u32() (uint32, error) {
	b, err := d.read(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func (d *decoder) u64() (uint64, error) {
	b, err := d.read(8)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}

// length reads an array/list length and checks it fits in what's left,
// so a corrupt length can't make us allocate gigabytes.
func (d *decoder) length(elemSize int) (int, error) {
	n, err := d.u32()
	if err != nil {
		return 0, err
	}
	l := int(int32(n))
	if l < 0 {
		return 0, fmt.Errorf("nbt: negative length %d", l)
	}
	if elemSize > 0 && l > d.r.Len()/elemSize {
		return 0, errTruncated
	}
	return l, nil
}

func (d *decoder) string() (string, error) {
	n, err := d.u16()
	if err != nil {
		return "", err
	}
	b, err := d.read(int(n))
	if err != nil {
		return "", err
	}
	return decodeMUTF8(b)
}

func (d *decoder) payload(t Type, depth int) (Tag, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("nbt: nested deeper than %d", maxDepth)
	}
	switch t {
	case TypeByte:
		b, err := d.byte()
		return Byte(int8(b)), err
	case TypeShort:
		v, err := d.u16()
		return Short(int16(v)), err
	case TypeInt:
		v, err := d.u32()
		return Int(int32(v)), err
	case TypeLong:
		v, err := d.u64()
		return Long(int64(v)), err
	case TypeFloat:
		v, err := d.u32()
		return Float(math.Float32frombits(v)), err
	case TypeDouble:
		v, err := d.u64()
		return Double(math.Float64frombits(v)), err
	case TypeByteArray:
		n, err := d.length(1)
		if err != nil {
			return nil, err
		}
		b, _ := d.read(n)
		a := make(ByteArray, n)
		for i, c := range b {
			a[i] = int8(c)
		}
		return a, nil
	case TypeString:
		s, err := d.string()
		return String(s), err
	case TypeList:
		et, err := d.byte()
		if err != nil {
			return nil, err
		}
		n, err := d.length(0)
		if err != nil {
			return nil, err
		}
		if Type(et) == TypeEnd && n > 0 || Type(et) != TypeEnd && !Type(et).Valid() {
			return nil, fmt.Errorf("nbt: list has invalid element type %d", et)
		}
		l := &List{Elem: Type(et)}
		if n > 0 {
			// Each element is at least 1 byte; cap the up-front allocation.
			l.Items = make([]Tag, 0, min(n, d.r.Len()))
		}
		for i := 0; i < n; i++ {
			item, err := d.payload(Type(et), depth+1)
			if err != nil {
				return nil, err
			}
			l.Items = append(l.Items, item)
		}
		return l, nil
	case TypeCompound:
		c := &Compound{}
		for {
			ct, err := d.byte()
			if err != nil {
				return nil, err
			}
			if Type(ct) == TypeEnd {
				return c, nil
			}
			if !Type(ct).Valid() {
				return nil, fmt.Errorf("nbt: invalid tag type %d", ct)
			}
			name, err := d.string()
			if err != nil {
				return nil, err
			}
			v, err := d.payload(Type(ct), depth+1)
			if err != nil {
				return nil, err
			}
			c.Entries = append(c.Entries, Entry{Name: name, Tag: v})
		}
	case TypeIntArray:
		n, err := d.length(4)
		if err != nil {
			return nil, err
		}
		b, _ := d.read(n * 4)
		a := make(IntArray, n)
		for i := range a {
			a[i] = int32(binary.BigEndian.Uint32(b[i*4:]))
		}
		return a, nil
	case TypeLongArray:
		n, err := d.length(8)
		if err != nil {
			return nil, err
		}
		b, _ := d.read(n * 8)
		a := make(LongArray, n)
		for i := range a {
			a[i] = int64(binary.BigEndian.Uint64(b[i*8:]))
		}
		return a, nil
	}
	return nil, fmt.Errorf("nbt: invalid tag type %d", byte(t))
}

// Encode serializes a named root tag to uncompressed NBT.
func Encode(name string, root Tag) ([]byte, error) {
	var buf bytes.Buffer
	e := &encoder{w: bufio.NewWriter(&buf)}
	e.w.WriteByte(byte(root.Type()))
	if err := e.string(name); err != nil {
		return nil, err
	}
	if err := e.payload(root, 0); err != nil {
		return nil, err
	}
	if err := e.w.Flush(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type encoder struct {
	w       *bufio.Writer
	scratch [8]byte
}

func (e *encoder) u16(v uint16) {
	binary.BigEndian.PutUint16(e.scratch[:2], v)
	e.w.Write(e.scratch[:2])
}

func (e *encoder) u32(v uint32) {
	binary.BigEndian.PutUint32(e.scratch[:4], v)
	e.w.Write(e.scratch[:4])
}

func (e *encoder) u64(v uint64) {
	binary.BigEndian.PutUint64(e.scratch[:8], v)
	e.w.Write(e.scratch[:8])
}

func (e *encoder) string(s string) error {
	b := encodeMUTF8(s)
	if len(b) > math.MaxUint16 {
		return fmt.Errorf("nbt: string is %d bytes, the limit is %d", len(b), math.MaxUint16)
	}
	e.u16(uint16(len(b)))
	e.w.Write(b)
	return nil
}

func (e *encoder) length(n int) error {
	if n > math.MaxInt32 {
		return fmt.Errorf("nbt: too many elements (%d)", n)
	}
	e.u32(uint32(n))
	return nil
}

func (e *encoder) payload(t Tag, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("nbt: nested deeper than %d", maxDepth)
	}
	switch v := t.(type) {
	case Byte:
		e.w.WriteByte(byte(v))
	case Short:
		e.u16(uint16(v))
	case Int:
		e.u32(uint32(v))
	case Long:
		e.u64(uint64(v))
	case Float:
		e.u32(math.Float32bits(float32(v)))
	case Double:
		e.u64(math.Float64bits(float64(v)))
	case ByteArray:
		if err := e.length(len(v)); err != nil {
			return err
		}
		for _, b := range v {
			e.w.WriteByte(byte(b))
		}
	case String:
		return e.string(string(v))
	case *List:
		elem := v.Elem
		if len(v.Items) > 0 && !elem.Valid() {
			return fmt.Errorf("nbt: list has items but element type %s", elem)
		}
		e.w.WriteByte(byte(elem))
		if err := e.length(len(v.Items)); err != nil {
			return err
		}
		for i, item := range v.Items {
			if item.Type() != elem {
				return fmt.Errorf("nbt: list of %s has a %s at index %d", elem, item.Type(), i)
			}
			if err := e.payload(item, depth+1); err != nil {
				return err
			}
		}
	case *Compound:
		for _, entry := range v.Entries {
			e.w.WriteByte(byte(entry.Tag.Type()))
			if err := e.string(entry.Name); err != nil {
				return err
			}
			if err := e.payload(entry.Tag, depth+1); err != nil {
				return err
			}
		}
		e.w.WriteByte(byte(TypeEnd))
	case IntArray:
		if err := e.length(len(v)); err != nil {
			return err
		}
		for _, n := range v {
			e.u32(uint32(n))
		}
	case LongArray:
		if err := e.length(len(v)); err != nil {
			return err
		}
		for _, n := range v {
			e.u64(uint64(n))
		}
	default:
		return fmt.Errorf("nbt: cannot encode %T", t)
	}
	return nil
}
