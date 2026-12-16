package sandbox

import (
	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/token"
)

const (
	flowOn scriptFlow = iota
	flowContinued
	flowBroken
	flowStopped
)

type scriptFlow int

func (f *scriptFollower) program(body []ast.Statement, frame *scriptFrame) scriptValue {
	scope := frame.child(false, f.uncertain)
	f.hoist(body, frame.enclosingFunction())
	var result scriptValue
	for _, statement := range body {
		if expression, isExpression := statement.(*ast.ExpressionStatement); isExpression {
			result = f.evaluate(expression.Expression, scope)
			continue
		}
		if f.execute(statement, scope) == flowStopped {
			break
		}
	}
	return result
}

func (f *scriptFollower) hoist(body []ast.Statement, frame *scriptFrame) {
	for _, statement := range body {
		if declaration, isFunction := statement.(*ast.FunctionDeclaration); isFunction && declaration.Function.Name != nil {
			name := declaration.Function.Name.Name.String()
			frame.names[name] = newFunction(declaration.Function, frame)
			f.register(name, frame.names[name])
		}
	}
}

func (f *scriptFollower) block(body []ast.Statement, frame *scriptFrame) scriptFlow {
	f.hoist(body, frame)
	for _, statement := range body {
		if flow := f.execute(statement, frame); flow != flowOn {
			return flow
		}
	}
	return flowOn
}

func (f *scriptFollower) execute(statement ast.Statement, frame *scriptFrame) scriptFlow {
	if f.exhausted() {
		return flowStopped
	}
	switch typed := statement.(type) {
	case *ast.ExpressionStatement:
		f.evaluate(typed.Expression, frame)
	case *ast.VariableStatement:
		f.declare(typed.List, frame, frame.enclosingFunction(), true)
	case *ast.LexicalDeclaration:
		f.declare(typed.List, frame, frame, false)
	case *ast.ClassDeclaration:
		f.defineClass(typed.Class, frame)
	case *ast.BlockStatement:
		return f.block(typed.List, frame.child(false, f.uncertain))
	case *ast.LabelledStatement:
		return f.execute(typed.Statement, frame)
	case *ast.IfStatement:
		return f.branch(typed, frame)
	case *ast.ReturnStatement:
		f.returns = append(f.returns, f.evaluate(typed.Argument, frame))
		return flowStopped
	case *ast.ThrowStatement:
		f.evaluate(typed.Argument, frame)
		return flowStopped
	case *ast.BranchStatement:
		if typed.Token == token.CONTINUE {
			return flowContinued
		}
		return flowBroken
	case *ast.TryStatement:
		return f.try(typed, frame)
	case *ast.SwitchStatement:
		f.choose(typed, frame)
	default:
		f.loop(statement, frame)
	}
	return flowOn
}

func (f *scriptFollower) branch(statement *ast.IfStatement, frame *scriptFrame) scriptFlow {
	holds, known := truth(f.evaluate(statement.Test, frame))
	if known && holds {
		return f.execute(statement.Consequent, frame)
	}
	if known {
		return f.optional(statement.Alternate, frame)
	}
	var taken, other scriptFlow
	f.uncertainly(func() {
		taken = f.execute(statement.Consequent, frame)
		other = f.optional(statement.Alternate, frame)
	})
	return min(taken, other)
}

func (f *scriptFollower) optional(statement ast.Statement, frame *scriptFrame) scriptFlow {
	if statement == nil {
		return flowOn
	}
	return f.execute(statement, frame)
}

func (f *scriptFollower) try(statement *ast.TryStatement, frame *scriptFrame) scriptFlow {
	flow := f.execute(statement.Body, frame)
	if statement.Catch != nil {
		f.uncertainly(func() {
			handler := frame.child(false, f.uncertain)
			if statement.Catch.Parameter != nil {
				f.bind(statement.Catch.Parameter, nil, handler, handler)
			}
			flow = min(flow, f.execute(statement.Catch.Body, handler))
		})
	}
	if statement.Finally != nil {
		flow = max(flow, f.execute(statement.Finally, frame))
	}
	return flow
}

func (f *scriptFollower) choose(statement *ast.SwitchStatement, frame *scriptFrame) {
	f.evaluate(statement.Discriminant, frame)
	f.uncertainly(func() {
		cases := frame.child(false, f.uncertain)
		for _, option := range statement.Body {
			f.evaluate(option.Test, cases)
			f.block(option.Consequent, cases)
		}
	})
}

func (f *scriptFollower) loop(statement ast.Statement, frame *scriptFrame) {
	scope := frame.child(false, f.uncertain)
	switch typed := statement.(type) {
	case *ast.ForOfStatement:
		f.loopOver(typed, scope)
	case *ast.ForInStatement:
		f.evaluate(typed.Source, scope)
		f.uncertainly(func() {
			f.bindInto(typed.Into, nil, scope)
			f.execute(typed.Body, scope)
		})
	case *ast.ForStatement:
		f.initialize(typed.Initializer, scope)
		f.repeat(typed.Test, typed.Body, scope)
		f.uncertainly(func() { f.evaluate(typed.Update, scope) })
	case *ast.WhileStatement:
		f.repeat(typed.Test, typed.Body, scope)
	case *ast.DoWhileStatement:
		f.uncertainly(func() { f.execute(typed.Body, scope) })
		f.evaluate(typed.Test, scope)
	}
}

func (f *scriptFollower) repeat(test ast.Expression, body ast.Statement, frame *scriptFrame) {
	f.evaluate(test, frame)
	f.uncertainly(func() { f.execute(body, frame) })
}

func (f *scriptFollower) loopOver(statement *ast.ForOfStatement, frame *scriptFrame) {
	list, isList := f.evaluate(statement.Source, frame).(*listValue)
	if !isList || len(list.items) > maxFollowedItems {
		f.uncertainly(func() {
			f.bindInto(statement.Into, nil, frame)
			f.execute(statement.Body, frame)
		})
		return
	}
	for _, item := range list.items {
		scope := frame.child(false, f.uncertain)
		f.bindInto(statement.Into, item, scope)
		if f.execute(statement.Body, scope) >= flowBroken {
			return
		}
	}
}

func (f *scriptFollower) initialize(initializer ast.ForLoopInitializer, frame *scriptFrame) {
	switch typed := initializer.(type) {
	case *ast.ForLoopInitializerExpression:
		f.evaluate(typed.Expression, frame)
	case *ast.ForLoopInitializerVarDeclList:
		f.declare(typed.List, frame, frame.enclosingFunction(), true)
	case *ast.ForLoopInitializerLexicalDecl:
		f.declare(typed.LexicalDeclaration.List, frame, frame, false)
	}
}

func (f *scriptFollower) bindInto(into ast.ForInto, value scriptValue, frame *scriptFrame) {
	switch typed := into.(type) {
	case *ast.ForIntoVar:
		f.bind(typed.Binding.Target, value, frame, frame.enclosingFunction())
	case *ast.ForDeclaration:
		f.bind(typed.Target, value, frame, frame)
	case *ast.ForIntoExpression:
		f.assign(typed.Expression, value, frame)
	}
}

func (f *scriptFollower) declare(bindings []*ast.Binding, frame, owner *scriptFrame, keeps bool) {
	for _, binding := range bindings {
		if binding.Initializer == nil && keeps {
			continue
		}
		f.bind(binding.Target, f.evaluate(binding.Initializer, frame), frame, owner)
	}
}

func (f *scriptFollower) bindParameters(parameters *ast.ParameterList, arguments []scriptValue, frame *scriptFrame) {
	if parameters == nil {
		return
	}
	for index, binding := range parameters.List {
		value := argumentAt(arguments, index)
		if value == nil && index >= len(arguments) && binding.Initializer != nil {
			value = f.evaluate(binding.Initializer, frame)
		}
		f.bind(binding.Target, value, frame, frame)
	}
	if parameters.Rest != nil {
		f.bind(parameters.Rest, nil, frame, frame)
	}
}

func (f *scriptFollower) bind(target ast.Expression, value scriptValue, frame, owner *scriptFrame) {
	switch typed := target.(type) {
	case *ast.Identifier:
		f.register(typed.Name.String(), value)
		owner.names[typed.Name.String()] = value
	case *ast.AssignExpression:
		if value == nil {
			value = f.evaluate(typed.Right, frame)
		}
		f.bind(typed.Left, value, frame, owner)
	case *ast.ArrayPattern:
		list, _ := value.(*listValue)
		for index, element := range typed.Elements {
			if list != nil {
				value = argumentAt(list.items, index)
			}
			f.bindPart(element, value, list != nil, frame, owner)
		}
		f.bindPart(typed.Rest, nil, false, frame, owner)
	case *ast.ObjectPattern:
		f.bindMembers(typed, value, frame, owner)
	}
}

func (f *scriptFollower) bindPart(target ast.Expression, value scriptValue, known bool, frame, owner *scriptFrame) {
	if target == nil {
		return
	}
	if !known {
		value = nil
	}
	f.bind(target, value, frame, owner)
}

func (f *scriptFollower) bindMembers(pattern *ast.ObjectPattern, value scriptValue, frame, owner *scriptFrame) {
	for _, property := range pattern.Properties {
		switch typed := property.(type) {
		case *ast.PropertyShort:
			name := typed.Name.Name.String()
			member := f.member(value, name, frame)
			if member == nil && typed.Initializer != nil {
				member = f.evaluate(typed.Initializer, frame)
			}
			f.register(name, member)
			owner.names[name] = member
		case *ast.PropertyKeyed:
			name, _ := f.propertyName(typed.Key, typed.Computed, frame)
			f.bind(typed.Value, f.member(value, name, frame), frame, owner)
		}
	}
	f.bindPart(pattern.Rest, nil, false, frame, owner)
}
