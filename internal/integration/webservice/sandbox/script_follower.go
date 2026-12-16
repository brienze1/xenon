package sandbox

import (
	"slices"
	"strings"

	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/parser"

	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/internal/domain/enums/runcheckkind"
)

const (
	maxScannedCalls    = 500
	maxVisitedNodes    = 400_000
	maxFollowedDepth   = 100
	maxFollowedItems   = 50
	maxFollowedText    = 1 << 20
	maxListItems       = 10_000
	copiedBytesPerNode = 256
	parsedBytesPerNode = 16
	classConstructor   = "constructor"
	defaultHttpMethod  = "GET"
	variablesHost      = "pm.variables"
	iterationDataHost  = "pm.iterationData"
	variableOpening    = "{{"
	variableClosing    = "}}"
	textConversionName = "toString"
)

var (
	hostRoots      = []string{"pm", "console", globalObject, "eval", "String"}
	variableScopes = []string{variablesHost, iterationDataHost, "pm.environment", "pm.collectionVariables", "pm.globals"}
)

type scriptFollower struct {
	variables map[string]map[string]scriptValue
	functions map[string][]*functionValue
	entered   map[ast.Node]int
	active    map[ast.Node]bool
	evaluated map[string]bool
	calls     []entity.ScannedCall
	returns   []scriptValue
	visited   int
	depth     int
	uncertain int
}

func newScriptFollower(scope entity.ScriptContext) *scriptFollower {
	variables := map[string]map[string]scriptValue{variablesHost: {}, iterationDataHost: {}}
	for name, value := range scope.IterationData {
		variables[iterationDataHost][name] = newText(entity.LocalVariableText(value))
	}
	scopes := map[string]entity.ScriptScope{variablesHost: scope.Scopes.Local, "pm.environment": scope.Scopes.Environment, "pm.collectionVariables": scope.Scopes.Collection, "pm.globals": scope.Scopes.Globals}
	for path, values := range scopes {
		variables[path] = map[string]scriptValue{}
		for name, text := range values.TextMap() {
			variables[path][name] = newText(text)
		}
	}
	return &scriptFollower{
		variables: variables,
		functions: map[string][]*functionValue{},
		entered:   map[ast.Node]int{},
		active:    map[ast.Node]bool{},
		evaluated: map[string]bool{},
		calls:     []entity.ScannedCall{},
	}
}

func (f *scriptFollower) follow(program *ast.Program) {
	global := &scriptFrame{names: map[string]scriptValue{}, this: hostValue{path: globalObject}, function: true}
	f.program(program.Body, global)
}

func (f *scriptFollower) exhausted() bool {
	f.visited++
	return f.visited > maxVisitedNodes || len(f.calls) >= maxScannedCalls
}

func (f *scriptFollower) join(left, right entity.KnownText) entity.KnownText {
	size := left.Size() + right.Size()
	f.visited += size / copiedBytesPerNode
	if size > maxFollowedText {
		return entity.NewUnknownText()
	}
	return left.Join(right)
}

func (f *scriptFollower) list(call entity.ScannedCall) {
	if len(f.calls) < maxScannedCalls {
		f.calls = append(f.calls, call)
	}
}

func (f *scriptFollower) uncertainly(follow func()) {
	f.uncertain++
	follow()
	f.uncertain--
}

func (f *scriptFollower) invoke(function *functionValue, receiver scriptValue, arguments []scriptValue) scriptValue {
	f.entered[function.node]++
	if f.active[function.node] || f.depth >= maxFollowedDepth || f.exhausted() {
		return nil
	}
	f.active[function.node] = true
	f.depth++
	outer := f.returns
	f.returns = nil
	defer func() {
		f.returns = outer
		f.depth--
		delete(f.active, function.node)
	}()

	frame := function.frame.child(true, f.uncertain)
	if !function.arrow {
		frame.this = receiver
		if function.receiver != nil {
			frame.this = function.receiver
		}
	}
	f.bindParameters(function.parameters, arguments, frame)
	if body, isExpression := function.body.(*ast.ExpressionBody); isExpression {
		return f.evaluate(body.Expression, frame)
	}
	if block, isBlock := function.body.(*ast.BlockStatement); isBlock {
		if f.block(block.List, frame) != flowStopped {
			f.returns = append(f.returns, nil)
		}
	}
	return f.returned()
}

func (f *scriptFollower) returned() scriptValue {
	if len(f.returns) == 0 {
		return nil
	}
	result := f.returns[0]
	for _, value := range f.returns[1:] {
		result = mergedValue(result, value)
	}
	return result
}

func (f *scriptFollower) invokeAll(values []scriptValue) {
	for _, value := range values {
		if function, isFunction := value.(*functionValue); isFunction {
			f.invoke(function, nil, nil)
		}
	}
}

func (f *scriptFollower) register(name string, value scriptValue) {
	function, isFunction := value.(*functionValue)
	if !isFunction || name == "" || name == classConstructor {
		return
	}
	known := f.functions[name]
	if at := slices.IndexFunc(known, func(other *functionValue) bool { return other.node == function.node }); at >= 0 {
		known[at] = function
		return
	}
	f.functions[name] = append(known, function)
}

func (f *scriptFollower) invokeNamed(name string, arguments []scriptValue) scriptValue {
	var result scriptValue
	for _, function := range slices.Clone(f.functions[name]) {
		result = mergedValue(f.invoke(function, nil, arguments), result)
	}
	return result
}

func (f *scriptFollower) callHost(path string, arguments []scriptValue) scriptValue {
	switch path {
	case "pm.test", "pm.test.skip":
		f.list(entity.ScannedCall{Kind: runcheckkind.Test, Text: knownText(argumentAt(arguments, 0))})
		if path == "pm.test" {
			f.invokeAll(arguments)
		}
		return nil
	case "pm.sendRequest":
		f.list(entity.ScannedCall{Kind: runcheckkind.SendRequest, Text: f.requestText(argumentAt(arguments, 0))})
		f.invokeAll(arguments)
		return nil
	case "String":
		return textValue{text: knownText(argumentAt(arguments, 0))}
	}
	if scope, method, found := cutLast(path); found && slices.Contains(variableScopes, scope) {
		return f.callScope(scope, method, arguments)
	}
	if !strings.HasPrefix(path, "console.") {
		f.invokeAll(arguments)
	}
	return nil
}

func (f *scriptFollower) callScope(scope, method string, arguments []scriptValue) scriptValue {
	name, exact := exactText(argumentAt(arguments, 0))
	switch method {
	case "get":
		if exact {
			return f.variable(scope, name)
		}
	case "replaceIn":
		return textValue{text: f.resolved(knownText(argumentAt(arguments, 0)))}
	case "set":
		f.change(scope, name, exact, argumentAt(arguments, 1))
	case "unset", "clear":
		f.change(scope, name, exact, nil)
	}
	return nil
}

func (f *scriptFollower) change(scope, name string, exact bool, value scriptValue) {
	if !exact {
		for known := range f.variables[scope] {
			f.variables[scope][known] = nil
		}
		return
	}
	if _, isText := value.(textValue); !isText || f.uncertain > 0 {
		value = nil
	}
	f.variables[scope][name] = value
}

func (f *scriptFollower) variable(scope, name string) scriptValue {
	if scope != variablesHost {
		return f.variables[scope][name]
	}
	for _, path := range variableScopes {
		if value, found := f.variables[path][name]; found {
			return value
		}
	}
	return nil
}

func (f *scriptFollower) resolved(text entity.KnownText) entity.KnownText {
	if !text.IsExact() {
		return f.resolvedParts(text)
	}
	result := entity.NewKnownText("")
	rest := text.String()
	for {
		before, after, opened := strings.Cut(rest, variableOpening)
		name, remaining, closed := strings.Cut(after, variableClosing)
		if !opened || !closed || f.exhausted() {
			return f.join(result, entity.NewKnownText(rest))
		}
		result = f.join(f.join(result, entity.NewKnownText(before)), knownText(f.variable(variablesHost, strings.TrimSpace(name))))
		rest = remaining
	}
}

func (f *scriptFollower) resolvedParts(text entity.KnownText) entity.KnownText {
	result := entity.KnownText{}
	for index, part := range text.Parts() {
		if index > 0 {
			result = result.Join(entity.NewUnknownText())
		}
		result = f.join(result, f.resolved(entity.NewKnownText(part)))
	}
	return result
}

func (f *scriptFollower) requestText(request scriptValue) entity.KnownText {
	method := entity.NewKnownText(defaultHttpMethod)
	url := request
	if object, isObject := request.(*objectValue); isObject {
		url = object.members["url"]
		if given, found := object.members["method"]; found {
			method = knownText(given).MapParts(strings.ToUpper)
		}
	}
	if address, isObject := url.(*objectValue); isObject {
		url = address.members["raw"]
	}
	text := f.resolved(knownText(url))
	if !text.IsNamed() {
		return entity.NewUnknownText()
	}
	return method.Join(entity.NewKnownText(" ")).Join(text)
}

func (f *scriptFollower) evaluateText(value scriptValue, frame *scriptFrame) scriptValue {
	text, exact := exactText(value)
	if !exact || f.evaluated[text] || f.depth >= maxFollowedDepth || f.exhausted() {
		return nil
	}
	f.visited += len(text) / parsedBytesPerNode
	program, err := parser.ParseFile(nil, scriptFile, text, 0)
	if err != nil {
		return nil
	}
	f.evaluated[text] = true
	f.depth++
	defer func() {
		f.depth--
		delete(f.evaluated, text)
	}()
	return f.program(program.Body, frame)
}

func cutLast(path string) (string, string, bool) {
	at := strings.LastIndex(path, ".")
	if at < 0 {
		return "", path, false
	}
	return path[:at], path[at+1:], true
}

func argumentAt(arguments []scriptValue, index int) scriptValue {
	if index >= len(arguments) {
		return nil
	}
	return arguments[index]
}
