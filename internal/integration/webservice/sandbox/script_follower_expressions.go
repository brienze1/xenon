package sandbox

import (
	"slices"
	"strconv"
	"strings"

	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/token"

	"github.com/brienze1/xenon/internal/domain/entity"
)

var textMethods = map[string]func(string) string{
	"toUpperCase":      strings.ToUpper,
	"toLowerCase":      strings.ToLower,
	textConversionName: func(text string) string { return text },
}

func (f *scriptFollower) evaluate(expression ast.Expression, frame *scriptFrame) scriptValue {
	if expression == nil || f.exhausted() {
		return nil
	}
	switch typed := expression.(type) {
	case *ast.StringLiteral:
		return newText(typed.Value.String())
	case *ast.NumberLiteral:
		return textValue{text: entity.NewKnownText(typed.Literal), kind: numberKind}
	case *ast.BooleanLiteral:
		return newBoolean(typed.Value)
	case *ast.NullLiteral:
		return textValue{text: entity.NewKnownText("null"), kind: emptyKind}
	case *ast.TemplateLiteral:
		return f.template(typed, frame)
	case *ast.Identifier:
		return f.identifier(typed.Name.String(), frame)
	case *ast.ThisExpression:
		return frame.this
	case *ast.FunctionLiteral:
		return newFunction(typed, frame)
	case *ast.ArrowFunctionLiteral:
		return &functionValue{node: typed, parameters: typed.ParameterList, body: typed.Body, frame: frame, source: typed.Source, arrow: true}
	case *ast.ClassLiteral:
		return f.defineClass(typed, frame)
	case *ast.ObjectLiteral:
		return f.object(typed, frame)
	case *ast.ArrayLiteral:
		return f.array(typed, frame)
	default:
		return f.operation(expression, frame)
	}
}

func (f *scriptFollower) operation(expression ast.Expression, frame *scriptFrame) scriptValue {
	switch typed := expression.(type) {
	case *ast.CallExpression:
		return f.call(typed, frame)
	case *ast.NewExpression:
		return f.construct(typed, frame)
	case *ast.DotExpression:
		return f.member(f.evaluate(typed.Left, frame), typed.Identifier.Name.String(), frame)
	case *ast.PrivateDotExpression:
		return f.member(f.evaluate(typed.Left, frame), privateName(&typed.Identifier), frame)
	case *ast.BracketExpression:
		return f.indexed(typed, frame)
	case *ast.Optional:
		return f.evaluate(typed.Expression, frame)
	case *ast.OptionalChain:
		return f.evaluate(typed.Expression, frame)
	case *ast.AwaitExpression:
		return f.evaluate(typed.Argument, frame)
	case *ast.YieldExpression:
		f.evaluate(typed.Argument, frame)
	case *ast.SpreadElement:
		f.evaluate(typed.Expression, frame)
	case *ast.SequenceExpression:
		return f.sequence(typed.Sequence, frame)
	case *ast.AssignExpression:
		return f.assignment(typed, frame)
	case *ast.ConditionalExpression:
		return f.conditional(typed, frame)
	case *ast.BinaryExpression:
		return f.binary(typed, frame)
	case *ast.UnaryExpression:
		return f.unary(typed, frame)
	}
	return nil
}

func (f *scriptFollower) template(literal *ast.TemplateLiteral, frame *scriptFrame) scriptValue {
	text := entity.KnownText{}
	for index, element := range literal.Elements {
		text = f.join(text, entity.NewKnownText(element.Parsed.String()))
		if index < len(literal.Expressions) {
			text = f.join(text, knownText(f.evaluate(literal.Expressions[index], frame)))
		}
	}
	if literal.Tag != nil {
		f.evaluate(literal.Tag, frame)
		return nil
	}
	return textValue{text: text}
}

func (f *scriptFollower) identifier(name string, frame *scriptFrame) scriptValue {
	if owner := frame.find(name); owner != nil {
		return owner.names[name]
	}
	if slices.Contains(hostRoots, name) {
		return hostValue{path: name}
	}
	return nil
}

func (f *scriptFollower) sequence(expressions []ast.Expression, frame *scriptFrame) scriptValue {
	var last scriptValue
	for _, expression := range expressions {
		last = f.evaluate(expression, frame)
	}
	return last
}

func (f *scriptFollower) array(literal *ast.ArrayLiteral, frame *scriptFrame) scriptValue {
	items, known := f.values(literal.Value, frame)
	if !known {
		return nil
	}
	return &listValue{items: items}
}

func (f *scriptFollower) values(expressions []ast.Expression, frame *scriptFrame) ([]scriptValue, bool) {
	values := make([]scriptValue, 0, len(expressions))
	known := true
	for _, expression := range expressions {
		spread, isSpread := expression.(*ast.SpreadElement)
		if !isSpread {
			values = append(values, f.evaluate(expression, frame))
			continue
		}
		if list, isList := f.evaluate(spread.Expression, frame).(*listValue); isList && len(values)+len(list.items) <= maxListItems {
			f.visited += len(list.items)
			values = append(values, list.items...)
			continue
		}
		known = false
	}
	return values, known
}

func (f *scriptFollower) object(literal *ast.ObjectLiteral, frame *scriptFrame) scriptValue {
	object := newObject(f.uncertain)
	for _, property := range literal.Value {
		switch typed := property.(type) {
		case *ast.PropertyShort:
			name := typed.Name.Name.String()
			object.members[name] = f.identifier(name, frame)
		case *ast.PropertyKeyed:
			f.keep(object, typed.Key, typed.Computed, f.evaluate(typed.Value, frame), frame)
		case *ast.SpreadElement:
			object.include(f.evaluate(typed.Expression, frame))
		}
	}
	return object
}

func (o *objectValue) include(value scriptValue) {
	other, isObject := value.(*objectValue)
	if !isObject {
		o.open = true
		return
	}
	for name, member := range other.members {
		o.members[name] = member
	}
	o.open = o.open || other.open
}

func (f *scriptFollower) keep(object *objectValue, key ast.Expression, computed bool, value scriptValue, frame *scriptFrame) {
	name, known := f.propertyName(key, computed, frame)
	if !known {
		object.open = true
		f.invokeAll([]scriptValue{value})
		return
	}
	f.register(name, value)
	object.members[name] = value
}

func (f *scriptFollower) propertyName(key ast.Expression, computed bool, frame *scriptFrame) (string, bool) {
	if !computed {
		switch typed := key.(type) {
		case *ast.Identifier:
			return typed.Name.String(), true
		case *ast.PrivateIdentifier:
			return privateName(typed), true
		}
	}
	return exactText(f.evaluate(key, frame))
}

func (f *scriptFollower) member(owner scriptValue, name string, frame *scriptFrame) scriptValue {
	switch typed := owner.(type) {
	case *objectValue:
		return typed.members[name]
	case hostValue:
		if typed.path != globalObject {
			return hostValue{path: typed.path + "." + name}
		}
		if global := frame.global(); global.names[name] != nil {
			return global.names[name]
		}
		return f.identifier(name, frame.global())
	default:
		return nil
	}
}

func (f *scriptFollower) indexed(expression *ast.BracketExpression, frame *scriptFrame) scriptValue {
	owner, key := f.evaluate(expression.Left, frame), f.evaluate(expression.Member, frame)
	name, known := exactText(key)
	if !known {
		return nil
	}
	if list, isList := owner.(*listValue); isList {
		for index, item := range list.items {
			if strconv.Itoa(index) == name {
				return item
			}
		}
		return nil
	}
	return f.member(owner, name, frame)
}

func (f *scriptFollower) assignment(expression *ast.AssignExpression, frame *scriptFrame) scriptValue {
	value := f.evaluate(expression.Right, frame)
	switch expression.Operator {
	case token.ASSIGN:
	case token.PLUS:
		value = f.joined(f.evaluate(expression.Left, frame), value)
	case token.LOGICAL_OR, token.COALESCE:
		value = mergedValue(f.evaluate(expression.Left, frame), value)
	default:
		value = nil
	}
	f.assign(expression.Left, value, frame)
	return value
}

func (f *scriptFollower) assign(target ast.Expression, value scriptValue, frame *scriptFrame) {
	switch typed := target.(type) {
	case *ast.Identifier:
		name := typed.Name.String()
		f.register(name, value)
		owner := frame.find(name)
		if owner == nil {
			owner = frame.global()
		}
		owner.names[name] = f.changed(owner.names[name], value, owner.depth)
	case *ast.DotExpression:
		f.assignMember(f.evaluate(typed.Left, frame), typed.Identifier.Name.String(), true, value, frame)
	case *ast.PrivateDotExpression:
		f.assignMember(f.evaluate(typed.Left, frame), privateName(&typed.Identifier), true, value, frame)
	case *ast.BracketExpression:
		name, known := exactText(f.evaluate(typed.Member, frame))
		f.assignMember(f.evaluate(typed.Left, frame), name, known, value, frame)
	case *ast.ArrayPattern, *ast.ObjectPattern:
		f.bind(typed, value, frame, frame)
	}
}

func (f *scriptFollower) assignMember(owner scriptValue, name string, known bool, value scriptValue, frame *scriptFrame) {
	f.register(name, value)
	if host, isHost := owner.(hostValue); isHost && host.path == globalObject && known {
		frame.global().names[name] = value
		return
	}
	object, isObject := owner.(*objectValue)
	if !isObject {
		return
	}
	if !known {
		object.open = true
		f.invokeAll([]scriptValue{value})
		return
	}
	object.members[name] = f.changed(object.members[name], value, object.depth)
}

func (f *scriptFollower) changed(before, after scriptValue, depth int) scriptValue {
	if f.uncertain <= depth {
		return after
	}
	if same, known := sameText(before, after); known && same {
		return after
	}
	if _, isText := after.(textValue); isText || after == nil {
		return nil
	}
	return after
}

func (f *scriptFollower) conditional(expression *ast.ConditionalExpression, frame *scriptFrame) scriptValue {
	holds, known := truth(f.evaluate(expression.Test, frame))
	if known && holds {
		return f.evaluate(expression.Consequent, frame)
	}
	if known {
		return f.evaluate(expression.Alternate, frame)
	}
	var result scriptValue
	f.uncertainly(func() {
		result = mergedValue(f.evaluate(expression.Consequent, frame), f.evaluate(expression.Alternate, frame))
	})
	return result
}

func (f *scriptFollower) binary(expression *ast.BinaryExpression, frame *scriptFrame) scriptValue {
	left := f.evaluate(expression.Left, frame)
	switch expression.Operator {
	case token.LOGICAL_AND, token.LOGICAL_OR, token.COALESCE:
		return f.logical(expression, left, frame)
	}
	right := f.evaluate(expression.Right, frame)
	same, known := sameText(left, right)
	switch expression.Operator {
	case token.PLUS:
		return f.joined(left, right)
	case token.STRICT_EQUAL:
		return booleanOrUnknown(same, known)
	case token.STRICT_NOT_EQUAL:
		return booleanOrUnknown(!same, known)
	default:
		return nil
	}
}

func (f *scriptFollower) logical(expression *ast.BinaryExpression, left scriptValue, frame *scriptFrame) scriptValue {
	holds, known := truth(left)
	if expression.Operator == token.COALESCE && left != nil {
		text, isText := left.(textValue)
		holds, known = !isText || text.kind != emptyKind, true
	}
	stops := holds != (expression.Operator == token.LOGICAL_AND)
	if known && stops {
		return left
	}
	if known {
		return f.evaluate(expression.Right, frame)
	}
	var right scriptValue
	f.uncertainly(func() { right = f.evaluate(expression.Right, frame) })
	if expression.Operator == token.LOGICAL_AND {
		return f.conjunction(right)
	}
	return mergedValue(left, right)
}

func (f *scriptFollower) conjunction(right scriptValue) scriptValue {
	if holds, known := truth(right); known && !holds {
		return right
	}
	return nil
}

func (f *scriptFollower) unary(expression *ast.UnaryExpression, frame *scriptFrame) scriptValue {
	value := f.evaluate(expression.Operand, frame)
	switch expression.Operator {
	case token.NOT:
		holds, known := truth(value)
		return booleanOrUnknown(!holds, known)
	case token.INCREMENT, token.DECREMENT:
		f.assign(expression.Operand, nil, frame)
	}
	return nil
}

func (f *scriptFollower) call(expression *ast.CallExpression, frame *scriptFrame) scriptValue {
	callee, receiver, name := f.callee(expression.Callee, frame)
	arguments, spread := f.values(expression.ArgumentList, frame)
	if !spread {
		defer f.invokeAll(arguments)
		arguments = nil
	}
	switch typed := callee.(type) {
	case *functionValue:
		return f.invokeWith(typed, receiver, arguments)
	case hostValue:
		if typed.path == "eval" {
			return f.evaluateText(argumentAt(arguments, 0), frame)
		}
		return f.callHost(typed.path, arguments)
	}
	if result, found := f.callBuiltIn(receiver, name, arguments); found {
		return result
	}
	if object, isObject := receiver.(*objectValue); !isObject || object.open {
		if len(f.functions[name]) > 0 {
			return f.invokeNamed(name, arguments)
		}
	}
	f.invokeAll(arguments)
	return nil
}

func (f *scriptFollower) invokeWith(function *functionValue, receiver scriptValue, arguments []scriptValue) scriptValue {
	before := make([]int, 0, len(arguments))
	for _, argument := range arguments {
		before = append(before, f.timesEntered(argument))
	}
	result := f.invoke(function, receiver, arguments)
	for index, argument := range arguments {
		if f.timesEntered(argument) == before[index] {
			f.invokeAll([]scriptValue{argument})
		}
	}
	return result
}

func (f *scriptFollower) timesEntered(value scriptValue) int {
	if function, isFunction := value.(*functionValue); isFunction {
		return f.entered[function.node]
	}
	return 0
}

func (f *scriptFollower) callee(expression ast.Expression, frame *scriptFrame) (scriptValue, scriptValue, string) {
	switch typed := expression.(type) {
	case *ast.DotExpression:
		receiver, name := f.evaluate(typed.Left, frame), typed.Identifier.Name.String()
		return f.member(receiver, name, frame), receiver, name
	case *ast.PrivateDotExpression:
		receiver, name := f.evaluate(typed.Left, frame), privateName(&typed.Identifier)
		return f.member(receiver, name, frame), receiver, name
	case *ast.Optional:
		return f.callee(typed.Expression, frame)
	case *ast.OptionalChain:
		return f.callee(typed.Expression, frame)
	case *ast.Identifier:
		return f.identifier(typed.Name.String(), frame), nil, typed.Name.String()
	default:
		return f.evaluate(expression, frame), nil, ""
	}
}

func (f *scriptFollower) callBuiltIn(receiver scriptValue, name string, arguments []scriptValue) (scriptValue, bool) {
	switch typed := receiver.(type) {
	case textValue:
		change, found := textMethods[name]
		if !found {
			return nil, false
		}
		f.visited += typed.text.Size() / copiedBytesPerNode
		return textValue{text: typed.text.MapParts(change)}, true
	case *functionValue:
		return f.forward(typed, name, arguments)
	case *listValue:
		callback, isFunction := argumentAt(arguments, 0).(*functionValue)
		if !isFunction || (name != "forEach" && name != "map") || len(typed.items) > maxFollowedItems {
			return nil, false
		}
		results := make([]scriptValue, 0, len(typed.items))
		for _, item := range typed.items {
			results = append(results, f.invoke(callback, nil, []scriptValue{item}))
		}
		return &listValue{items: results}, true
	default:
		return nil, false
	}
}

func (f *scriptFollower) forward(function *functionValue, name string, arguments []scriptValue) (scriptValue, bool) {
	switch name {
	case "call":
		return f.invokeWith(function, argumentAt(arguments, 0), arguments[min(1, len(arguments)):]), true
	case "apply":
		list, _ := argumentAt(arguments, 1).(*listValue)
		if list == nil {
			list = &listValue{}
		}
		return f.invokeWith(function, argumentAt(arguments, 0), list.items), true
	case "bind":
		bound := *function
		bound.receiver = argumentAt(arguments, 0)
		return &bound, true
	case textConversionName:
		return newText(function.source), true
	default:
		return nil, false
	}
}

func (f *scriptFollower) construct(expression *ast.NewExpression, frame *scriptFrame) scriptValue {
	callee := f.evaluate(expression.Callee, frame)
	arguments, _ := f.values(expression.ArgumentList, frame)
	instance := newObject(f.uncertain)
	switch typed := callee.(type) {
	case *functionValue:
		f.invokeWith(typed, instance, arguments)
		return instance
	case *objectValue:
		if typed.class != nil {
			f.instantiate(typed.class, instance, arguments)
			return instance
		}
	}
	f.invokeAll(arguments)
	return nil
}

func (f *scriptFollower) defineClass(literal *ast.ClassLiteral, frame *scriptFrame) scriptValue {
	class := &classValue{literal: literal, frame: frame.child(false, f.uncertain)}
	statics := newObject(f.uncertain)
	statics.class = class
	if base, isClass := f.evaluate(literal.SuperClass, frame).(*objectValue); isClass {
		class.base = base.class
	}
	if literal.Name != nil {
		frame.names[literal.Name.Name.String()] = statics
	}
	f.defineMembers(class, statics, true)
	return statics
}

func (f *scriptFollower) defineMembers(class *classValue, owner *objectValue, static bool) {
	frame := class.frame.child(false, f.uncertain)
	frame.this = owner
	for _, element := range class.literal.Body {
		switch typed := element.(type) {
		case *ast.MethodDefinition:
			if typed.Static == static {
				f.keep(owner, typed.Key, typed.Computed, newFunction(typed.Body, frame), frame)
			}
		case *ast.FieldDefinition:
			if typed.Static == static {
				f.keep(owner, typed.Key, typed.Computed, f.evaluate(typed.Initializer, frame), frame)
			}
		case *ast.ClassStaticBlock:
			if static {
				f.execute(typed.Block, frame)
			}
		}
	}
}

func (f *scriptFollower) instantiate(class *classValue, instance *objectValue, arguments []scriptValue) {
	if class.base != nil && class.base != class && f.depth < maxFollowedDepth {
		f.depth++
		f.instantiate(class.base, instance, nil)
		f.depth--
	}
	delete(instance.members, classConstructor)
	f.defineMembers(class, instance, false)
	if constructor, found := instance.members[classConstructor].(*functionValue); found {
		f.invokeWith(constructor, instance, arguments)
	}
}

func newFunction(literal *ast.FunctionLiteral, frame *scriptFrame) *functionValue {
	return &functionValue{node: literal, parameters: literal.ParameterList, body: literal.Body, frame: frame, source: literal.Source}
}

func privateName(identifier *ast.PrivateIdentifier) string {
	return "#" + identifier.Name.String()
}

func (f *scriptFollower) joined(left, right scriptValue) scriptValue {
	a, leftIsText := left.(textValue)
	b, rightIsText := right.(textValue)
	if leftIsText && rightIsText && a.kind != textKind && b.kind != textKind {
		return nil
	}
	if left == nil && rightIsText && b.kind != textKind || right == nil && leftIsText && a.kind != textKind {
		return nil
	}
	return textValue{text: f.join(knownText(left), knownText(right))}
}

func booleanOrUnknown(value, known bool) scriptValue {
	if !known {
		return nil
	}
	return newBoolean(value)
}
