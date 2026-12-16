// Package nbt reads and writes Minecraft Java Edition NBT data.
//
// Compound entries keep their file order so that an unmodified file is
// written back byte for byte (after decompression).
package nbt

import "fmt"

// Type is an NBT tag type ID.
type Type byte

const (
	TypeEnd       Type = 0
	TypeByte      Type = 1
	TypeShort     Type = 2
	TypeInt       Type = 3
	TypeLong      Type = 4
	TypeFloat     Type = 5
	TypeDouble    Type = 6
	TypeByteArray Type = 7
	TypeString    Type = 8
	TypeList      Type = 9
	TypeCompound  Type = 10
	TypeIntArray  Type = 11
	TypeLongArray Type = 12
)

var typeNames = [...]string{
	"End", "Byte", "Short", "Int", "Long", "Float", "Double",
	"ByteArray", "String", "List", "Compound", "IntArray", "LongArray",
}

func (t Type) String() string {
	if int(t) < len(typeNames) {
		return typeNames[t]
	}
	return fmt.Sprintf("Type(%d)", byte(t))
}

// Valid reports whether t is one of the 12 value types (End excluded).
func (t Type) Valid() bool { return t >= TypeByte && t <= TypeLongArray }

// Tag is one of the value types below.
type Tag interface {
	Type() Type
}

type (
	Byte      int8
	Short     int16
	Int       int32
	Long      int64
	Float     float32
	Double    float64
	ByteArray []int8
	String    string
	IntArray  []int32
	LongArray []int64
)

// List holds elements that all have type Elem. An empty list may have
// Elem == TypeEnd, which is what Minecraft writes for empty lists.
type List struct {
	Elem  Type
	Items []Tag
}

// Entry is a named member of a Compound.
type Entry struct {
	Name string
	Tag  Tag
}

// Compound is an ordered set of uniquely named tags.
type Compound struct {
	Entries []Entry
}

func (Byte) Type() Type      { return TypeByte }
func (Short) Type() Type     { return TypeShort }
func (Int) Type() Type       { return TypeInt }
func (Long) Type() Type      { return TypeLong }
func (Float) Type() Type     { return TypeFloat }
func (Double) Type() Type    { return TypeDouble }
func (ByteArray) Type() Type { return TypeByteArray }
func (String) Type() Type    { return TypeString }
func (*List) Type() Type     { return TypeList }
func (*Compound) Type() Type { return TypeCompound }
func (IntArray) Type() Type  { return TypeIntArray }
func (LongArray) Type() Type { return TypeLongArray }

// Index returns the position of the entry called name, or -1.
func (c *Compound) Index(name string) int {
	for i, e := range c.Entries {
		if e.Name == name {
			return i
		}
	}
	return -1
}

// Get returns the tag called name, or nil.
func (c *Compound) Get(name string) Tag {
	if i := c.Index(name); i >= 0 {
		return c.Entries[i].Tag
	}
	return nil
}

// Zero returns the empty value of type t.
func Zero(t Type) (Tag, error) {
	switch t {
	case TypeByte:
		return Byte(0), nil
	case TypeShort:
		return Short(0), nil
	case TypeInt:
		return Int(0), nil
	case TypeLong:
		return Long(0), nil
	case TypeFloat:
		return Float(0), nil
	case TypeDouble:
		return Double(0), nil
	case TypeByteArray:
		return ByteArray{}, nil
	case TypeString:
		return String(""), nil
	case TypeList:
		return &List{Elem: TypeEnd}, nil
	case TypeCompound:
		return &Compound{}, nil
	case TypeIntArray:
		return IntArray{}, nil
	case TypeLongArray:
		return LongArray{}, nil
	}
	return nil, fmt.Errorf("nbt: no value type %d", byte(t))
}
