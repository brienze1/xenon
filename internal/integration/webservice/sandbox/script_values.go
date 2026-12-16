package sandbox

import (
	"strconv"

	"github.com/dop251/goja/ast"

	"github.com/brienze1/xenon/internal/domain/entity"
)

const (
	textKind valueKind = iota
	numberKind
	booleanKind
	emptyKind
)

const globalObject = "globalThis"

type valueKind int

type scriptValue any

type textValue struct {
	text entity.KnownText
	kind valueKind
}

type functionValue struct {
	node       ast.Node
	parameters *ast.ParameterList
	body       ast.Node
	frame      *scriptFrame
	receiver   scriptValue
	source     string
	arrow      bool
}

type objectValue struct {
	members map[string]scriptValue
	class   *classValue
	depth   int
	open    bool
}

type classValue struct {
	literal *ast.ClassLiteral
	frame   *scriptFrame
	base    *classValue
}

type listValue struct {
	items []scriptValue
}

type hostValue struct {
	path string
}

type scriptFrame struct {
	names    map[string]scriptValue
	parent   *scriptFrame
	this     scriptValue
	depth    int
	function bool
}

func newText(text string) textValue {
	return textValue{text: entity.NewKnownText(text)}
}

func newBoolean(value bool) textValue {
	return textValue{text: entity.NewKnownText(strconv.FormatBool(value)), kind: booleanKind}
}

func newObject(depth int) *objectValue {
	return &objectValue{members: map[string]scriptValue{}, depth: depth}
}

func (f *scriptFrame) child(function bool, depth int) *scriptFrame {
	return &scriptFrame{names: map[string]scriptValue{}, parent: f, this: f.this, function: function, depth: depth}
}

func (f *scriptFrame) find(name string) *scriptFrame {
	for frame := f; frame != nil; frame = frame.parent {
		if _, found := frame.names[name]; found {
			return frame
		}
	}
	return nil
}

func (f *scriptFrame) global() *scriptFrame {
	frame := f
	for frame.parent != nil {
		frame = frame.parent
	}
	return frame
}

func (f *scriptFrame) enclosingFunction() *scriptFrame {
	frame := f
	for !frame.function && frame.parent != nil {
		frame = frame.parent
	}
	return frame
}

func exactText(value scriptValue) (string, bool) {
	text, isText := value.(textValue)
	if !isText || !text.text.IsExact() {
		return "", false
	}
	return text.text.String(), true
}

func knownText(value scriptValue) entity.KnownText {
	switch typed := value.(type) {
	case textValue:
		return typed.text
	case *functionValue:
		return entity.NewKnownText(typed.source)
	default:
		return entity.NewUnknownText()
	}
}

func truth(value scriptValue) (bool, bool) {
	switch typed := value.(type) {
	case nil, hostValue:
		return false, false
	case textValue:
		return typed.truth()
	default:
		return true, true
	}
}

func (t textValue) truth() (bool, bool) {
	if !t.text.IsExact() {
		return t.text.IsNamed(), t.text.IsNamed()
	}
	text := t.text.String()
	switch t.kind {
	case numberKind:
		return text != "0", true
	case booleanKind:
		return text == "true", true
	case emptyKind:
		return false, true
	default:
		return text != "", true
	}
}

func sameText(left, right scriptValue) (bool, bool) {
	a, leftExact := exactText(left)
	b, rightExact := exactText(right)
	if !leftExact || !rightExact {
		return false, false
	}
	return a == b && left.(textValue).kind == right.(textValue).kind, true
}

func mergedValue(a, b scriptValue) scriptValue {
	if _, isText := a.(textValue); isText || a == nil {
		if same, known := sameText(a, b); known && same {
			return a
		}
		if _, isText := b.(textValue); isText {
			return nil
		}
		return b
	}
	return a
}
