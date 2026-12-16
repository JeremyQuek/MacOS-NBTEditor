package nbt

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Seg is one step of a Path: a compound entry name or a list/array index.
type Seg struct {
	Name    string
	Index   int
	IsIndex bool
}

// Path addresses a tag (or an array element) from the root.
type Path []Seg

func (p Path) String() string {
	var b strings.Builder
	for _, s := range p {
		if s.IsIndex {
			fmt.Fprintf(&b, "[%d]", s.Index)
		} else {
			if b.Len() > 0 {
				b.WriteByte('.')
			}
			b.WriteString(s.Name)
		}
	}
	return b.String()
}

// PathFromJSON converts a decoded JSON array of strings and numbers.
func PathFromJSON(raw []any) (Path, error) {
	p := make(Path, len(raw))
	for i, v := range raw {
		switch v := v.(type) {
		case string:
			p[i] = Seg{Name: v}
		case float64:
			if v != math.Trunc(v) || v < 0 {
				return nil, fmt.Errorf("bad index %v", v)
			}
			p[i] = Seg{Index: int(v), IsIndex: true}
		default:
			return nil, fmt.Errorf("bad path segment %v", v)
		}
	}
	return p, nil
}

var errNotFound = errors.New("tag not found")

// locate finds the tag at p and returns it with a function that replaces it.
func locate(root *Tag, p Path) (Tag, func(Tag), error) {
	cur := *root
	set := func(t Tag) { *root = t }
	for _, s := range p {
		switch v := cur.(type) {
		case *Compound:
			if s.IsIndex {
				return nil, nil, errNotFound
			}
			i := v.Index(s.Name)
			if i < 0 {
				return nil, nil, fmt.Errorf("no tag named %q", s.Name)
			}
			cur, set = v.Entries[i].Tag, func(t Tag) { v.Entries[i].Tag = t }
		case *List:
			if !s.IsIndex || s.Index >= len(v.Items) {
				return nil, nil, errNotFound
			}
			i := s.Index
			cur, set = v.Items[i], func(t Tag) { v.Items[i] = t }
		case ByteArray:
			if !s.IsIndex || s.Index >= len(v) {
				return nil, nil, errNotFound
			}
			i := s.Index
			cur, set = Byte(v[i]), func(t Tag) { v[i] = int8(t.(Byte)) }
		case IntArray:
			if !s.IsIndex || s.Index >= len(v) {
				return nil, nil, errNotFound
			}
			i := s.Index
			cur, set = Int(v[i]), func(t Tag) { v[i] = int32(t.(Int)) }
		case LongArray:
			if !s.IsIndex || s.Index >= len(v) {
				return nil, nil, errNotFound
			}
			i := s.Index
			cur, set = Long(v[i]), func(t Tag) { v[i] = int64(t.(Long)) }
		default:
			return nil, nil, errNotFound
		}
	}
	return cur, set, nil
}

// Format returns the text shown for a single value.
func Format(t Tag) string {
	switch v := t.(type) {
	case Byte:
		return strconv.FormatInt(int64(v), 10)
	case Short:
		return strconv.FormatInt(int64(v), 10)
	case Int:
		return strconv.FormatInt(int64(v), 10)
	case Long:
		return strconv.FormatInt(int64(v), 10)
	case Float:
		return formatFloat(float64(v), 32)
	case Double:
		return formatFloat(float64(v), 64)
	case String:
		return string(v)
	}
	return ""
}

// formatFloat writes the shortest text that parses back to the same value,
// in plain decimals unless the number is very large or very small.
func formatFloat(f float64, bits int) string {
	if a := math.Abs(f); a == 0 || a >= 1e-4 && a < 1e21 {
		return strconv.FormatFloat(f, 'f', -1, bits)
	}
	return strconv.FormatFloat(f, 'g', -1, bits)
}

// Parse reads text as a value of type t. Only single values can be parsed.
func Parse(t Type, text string) (Tag, error) {
	s := strings.TrimSpace(text)
	switch t {
	case TypeByte, TypeShort, TypeInt, TypeLong:
		bits := map[Type]int{TypeByte: 8, TypeShort: 16, TypeInt: 32, TypeLong: 64}[t]
		n, err := strconv.ParseInt(s, 10, bits)
		if err != nil {
			lo, hi := intRange(bits)
			return nil, fmt.Errorf("%s must be a whole number from %d to %d", t, lo, hi)
		}
		switch t {
		case TypeByte:
			return Byte(n), nil
		case TypeShort:
			return Short(n), nil
		case TypeInt:
			return Int(n), nil
		}
		return Long(n), nil
	case TypeFloat:
		f, err := strconv.ParseFloat(s, 32)
		if err != nil {
			return nil, fmt.Errorf("%q is not a valid Float", s)
		}
		return Float(f), nil
	case TypeDouble:
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a valid Double", s)
		}
		return Double(f), nil
	case TypeString:
		if len(encodeMUTF8(text)) > math.MaxUint16 {
			return nil, fmt.Errorf("text is too long (limit %d bytes)", math.MaxUint16)
		}
		return String(text), nil
	}
	return nil, fmt.Errorf("%s values can't be typed in directly", t)
}

func intRange(bits int) (int64, int64) {
	hi := int64(1)<<(bits-1) - 1
	return -hi - 1, hi
}

// SetValue parses text and stores it at p. It reports false when the
// value didn't change, so untouched floats keep their exact bits.
func SetValue(root *Tag, p Path, text string) (bool, error) {
	cur, set, err := locate(root, p)
	if err != nil {
		return false, err
	}
	if Format(cur) == text {
		return false, nil
	}
	v, err := Parse(cur.Type(), text)
	if err != nil {
		return false, err
	}
	set(v)
	return true, nil
}

// Rename changes the name of the compound entry at p.
func Rename(root *Tag, p Path, name string) error {
	if len(p) == 0 || p[len(p)-1].IsIndex {
		return errors.New("only tags inside a compound have names")
	}
	if name == "" {
		return errors.New("name can't be empty")
	}
	if len(encodeMUTF8(name)) > math.MaxUint16 {
		return errors.New("name is too long")
	}
	parent, _, err := locate(root, p[:len(p)-1])
	if err != nil {
		return err
	}
	c := parent.(*Compound)
	old := p[len(p)-1].Name
	if old == name {
		return nil
	}
	if c.Index(name) >= 0 {
		return fmt.Errorf("a tag named %q already exists here", name)
	}
	i := c.Index(old)
	if i < 0 {
		return errNotFound
	}
	c.Entries[i].Name = name
	return nil
}

// Delete removes the tag or array element at p.
func Delete(root *Tag, p Path) error {
	if len(p) == 0 {
		return errors.New("the root tag can't be deleted")
	}
	last := p[len(p)-1]
	parent, setParent, err := locate(root, p[:len(p)-1])
	if err != nil {
		return err
	}
	switch v := parent.(type) {
	case *Compound:
		i := v.Index(last.Name)
		if last.IsIndex || i < 0 {
			return errNotFound
		}
		v.Entries = append(v.Entries[:i], v.Entries[i+1:]...)
	case *List:
		if !last.IsIndex || last.Index >= len(v.Items) {
			return errNotFound
		}
		v.Items = append(v.Items[:last.Index], v.Items[last.Index+1:]...)
	case ByteArray:
		if !last.IsIndex || last.Index >= len(v) {
			return errNotFound
		}
		setParent(append(v[:last.Index:last.Index], v[last.Index+1:]...))
	case IntArray:
		if !last.IsIndex || last.Index >= len(v) {
			return errNotFound
		}
		setParent(append(v[:last.Index:last.Index], v[last.Index+1:]...))
	case LongArray:
		if !last.IsIndex || last.Index >= len(v) {
			return errNotFound
		}
		setParent(append(v[:last.Index:last.Index], v[last.Index+1:]...))
	default:
		return errNotFound
	}
	return nil
}

// Add appends a new empty tag to the container at p and returns its path.
// name is used for compounds; t is ignored for arrays (they get a 0).
func Add(root *Tag, p Path, name string, t Type) (Path, error) {
	parent, setParent, err := locate(root, p)
	if err != nil {
		return nil, err
	}
	child := func(s Seg) Path { return append(append(Path{}, p...), s) }
	switch v := parent.(type) {
	case *Compound:
		if name == "" {
			return nil, errors.New("name can't be empty")
		}
		if v.Index(name) >= 0 {
			return nil, fmt.Errorf("a tag named %q already exists here", name)
		}
		z, err := Zero(t)
		if err != nil {
			return nil, err
		}
		v.Entries = append(v.Entries, Entry{Name: name, Tag: z})
		return child(Seg{Name: name}), nil
	case *List:
		if len(v.Items) == 0 {
			v.Elem = t
		} else if t != v.Elem {
			return nil, fmt.Errorf("this list holds %s tags", v.Elem)
		}
		z, err := Zero(t)
		if err != nil {
			return nil, err
		}
		v.Items = append(v.Items, z)
		return child(Seg{Index: len(v.Items) - 1, IsIndex: true}), nil
	case ByteArray:
		setParent(append(v, 0))
		return child(Seg{Index: len(v), IsIndex: true}), nil
	case IntArray:
		setParent(append(v, 0))
		return child(Seg{Index: len(v), IsIndex: true}), nil
	case LongArray:
		setParent(append(v, 0))
		return child(Seg{Index: len(v), IsIndex: true}), nil
	}
	return nil, errors.New("tags can only be added to a compound, list or array")
}
