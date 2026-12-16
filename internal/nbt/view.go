package nbt

// Node is the JSON shape the interface renders. Longs and floating-point
// values are sent as text so JavaScript numbers can't round them.
type Node struct {
	Type     Type   `json:"t"`
	Name     string `json:"n"`
	Value    any    `json:"v"`
	Elem     Type   `json:"e,omitempty"`
	Children []Node `json:"c,omitempty"`
}

// View converts a tag tree to Nodes.
func View(name string, t Tag) Node {
	n := Node{Type: t.Type(), Name: name}
	switch v := t.(type) {
	case Byte, Short, Int, Long, Float, Double, String:
		n.Value = Format(v)
	case ByteArray:
		a := make([]int8, len(v))
		copy(a, v)
		n.Value = a
	case IntArray:
		a := make([]int32, len(v))
		copy(a, v)
		n.Value = a
	case LongArray:
		a := make([]string, len(v))
		for i, x := range v {
			a[i] = Format(Long(x))
		}
		n.Value = a
	case *List:
		n.Elem = v.Elem
		n.Children = make([]Node, len(v.Items))
		for i, item := range v.Items {
			n.Children[i] = View("", item)
		}
	case *Compound:
		n.Children = make([]Node, len(v.Entries))
		for i, e := range v.Entries {
			n.Children[i] = View(e.Name, e.Tag)
		}
	}
	return n
}
