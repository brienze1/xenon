package sandbox

import (
	"reflect"
	"slices"

	"github.com/dop251/goja/ast"
)

const (
	classConstructor = "constructor"
	textConversion   = "String"
)

var (
	astPackage     = reflect.TypeFor[ast.Program]().PkgPath()
	builtInRoots   = []string{"pm", "console"}
	callForwarders = []string{"call", "apply", "bind"}
)

type scriptCalls struct {
	unreached map[string][]ast.Expression
	reached   map[string]bool
	found     []*ast.CallExpression
}

func reachableCalls(program *ast.Program) []*ast.CallExpression {
	calls := &scriptCalls{unreached: map[string][]ast.Expression{}, reached: map[string]bool{}}
	calls.walk(program.Body)
	slices.SortStableFunc(calls.found, func(a, b *ast.CallExpression) int { return int(a.Idx0()) - int(b.Idx0()) })
	return calls.found
}

func (c *scriptCalls) walk(node any) {
	c.walkValue(reflect.ValueOf(node))
}

func (c *scriptCalls) walkValue(value reflect.Value) {
	switch value.Kind() {
	case reflect.Interface:
		c.walkValue(value.Elem())
	case reflect.Pointer:
		if !value.IsNil() && !c.walkedAsFunctionOrCall(value.Interface()) {
			c.walkValue(value.Elem())
		}
	case reflect.Slice:
		for index := range value.Len() {
			c.walkValue(value.Index(index))
		}
	case reflect.Struct:
		c.walkFields(value)
	}
}

func (c *scriptCalls) walkFields(value reflect.Value) {
	if value.Type().PkgPath() != astPackage {
		return
	}
	for index := range value.NumField() {
		if value.Type().Field(index).IsExported() {
			c.walkValue(value.Field(index))
		}
	}
}

func (c *scriptCalls) walkedAsFunctionOrCall(node any) bool {
	switch typed := node.(type) {
	case *ast.FunctionDeclaration:
		c.define(functionName(typed.Function), typed.Function)
	case *ast.Binding:
		return c.defineFunction(calleeName(typed.Target), typed.Initializer)
	case *ast.AssignExpression:
		return c.defineFunction(calleeName(typed.Left), typed.Right)
	case *ast.PropertyKeyed:
		return c.defineFunction(memberKey(typed.Key, typed.Computed), typed.Value)
	case *ast.FieldDefinition:
		return c.defineFunction(memberKey(typed.Key, typed.Computed), typed.Initializer)
	case *ast.MethodDefinition:
		return c.defineFunction(memberKey(typed.Key, typed.Computed), typed.Body)
	case *ast.FunctionLiteral:
		c.walk(typed.ParameterList)
		c.walk(typed.Body)
	case *ast.ArrowFunctionLiteral:
		c.walk(typed.ParameterList)
		c.walk(typed.Body)
	case *ast.CallExpression:
		c.found = append(c.found, typed)
		c.reachCall(typed.Callee, typed.ArgumentList)
		return false
	case *ast.NewExpression:
		c.reachCall(typed.Callee, typed.ArgumentList)
		return false
	default:
		return false
	}
	return true
}

func (c *scriptCalls) defineFunction(name string, value ast.Expression) bool {
	if name == "" || name == classConstructor || !isFunction(value) {
		return false
	}
	c.define(name, value)
	return true
}

func (c *scriptCalls) define(name string, function ast.Expression) {
	if c.reached[name] {
		c.walk(function)
		return
	}
	c.unreached[name] = append(c.unreached[name], function)
}

func (c *scriptCalls) reachCall(callee ast.Expression, arguments []ast.Expression) {
	name := calleeName(callee)
	if !slices.Contains(builtInRoots, rootName(callee)) {
		c.reach(name)
	}
	if name == textConversion {
		return
	}
	for _, argument := range arguments {
		c.reach(calleeName(argument))
	}
}

func (c *scriptCalls) reach(name string) {
	if name == "" || c.reached[name] {
		return
	}
	c.reached[name] = true
	functions := c.unreached[name]
	delete(c.unreached, name)
	for _, function := range functions {
		c.walk(function)
	}
}

func isFunction(expression ast.Expression) bool {
	switch expression.(type) {
	case *ast.FunctionLiteral, *ast.ArrowFunctionLiteral:
		return true
	default:
		return false
	}
}

func functionName(function *ast.FunctionLiteral) string {
	if function.Name == nil {
		return ""
	}
	return function.Name.Name.String()
}

func memberKey(key ast.Expression, computed bool) string {
	if computed {
		return ""
	}
	name, _ := literalKey(key)
	return name
}

func calleeName(node ast.Node) string {
	switch typed := node.(type) {
	case *ast.Identifier:
		return typed.Name.String()
	case *ast.DotExpression:
		if name := typed.Identifier.Name.String(); !slices.Contains(callForwarders, name) {
			return name
		}
		return calleeName(typed.Left)
	case *ast.Optional:
		return calleeName(typed.Expression)
	case *ast.OptionalChain:
		return calleeName(typed.Expression)
	default:
		return ""
	}
}

func rootName(node ast.Node) string {
	switch typed := node.(type) {
	case *ast.DotExpression:
		return rootName(typed.Left)
	case *ast.Optional:
		return rootName(typed.Expression)
	case *ast.OptionalChain:
		return rootName(typed.Expression)
	default:
		return calleeName(node)
	}
}
