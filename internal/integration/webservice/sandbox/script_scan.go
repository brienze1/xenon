package sandbox

import (
	"context"
	"reflect"
	"slices"
	"strings"

	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/parser"

	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/internal/domain/enums/runcheckkind"
	"github.com/brienze1/xenon/pkg/logger"
)

var astPackage = reflect.TypeFor[ast.Program]().PkgPath()

// Scan lists the pm.test and pm.sendRequest calls of a script's source in source order, ignoring comments and
// strings; a script that does not parse has none.
func (w *scriptRunnerWebservice) Scan(ctx context.Context, script entity.ScriptRef) entity.ScriptScan {
	logger.Debug(ctx, "Started", map[string]any{"script": script.Label()})

	scan := entity.ScriptScan{Calls: []entity.ScannedCall{}}
	if strings.TrimSpace(script.Text) == "" {
		logger.Debug(ctx, "Finished", map[string]any{"script": script.Label(), "calls": 0})
		return scan
	}
	program, err := parser.ParseFile(nil, scriptFile, wrap(script.Text), 0)
	if err != nil {
		logger.Debug(ctx, "Finished", map[string]any{"script": script.Label(), "calls": 0})
		return scan
	}
	calls := make([]*ast.CallExpression, 0)
	collectCalls(reflect.ValueOf(program), &calls)
	slices.SortStableFunc(calls, func(a, b *ast.CallExpression) int { return int(a.Idx0()) - int(b.Idx0()) })
	for _, call := range calls {
		if scanned, found := scannedCall(call); found {
			scan.Calls = append(scan.Calls, scanned)
		}
	}

	logger.Debug(ctx, "Finished", map[string]any{"script": script.Label(), "calls": len(scan.Calls)})
	return scan
}

func collectCalls(value reflect.Value, calls *[]*ast.CallExpression) {
	switch value.Kind() {
	case reflect.Pointer, reflect.Interface:
		if value.IsNil() {
			return
		}
		if call, isCall := value.Interface().(*ast.CallExpression); isCall && value.Kind() == reflect.Pointer {
			*calls = append(*calls, call)
		}
		collectCalls(value.Elem(), calls)
	case reflect.Slice:
		for index := range value.Len() {
			collectCalls(value.Index(index), calls)
		}
	case reflect.Struct:
		if value.Type().PkgPath() != astPackage {
			return
		}
		for index := range value.NumField() {
			if value.Type().Field(index).IsExported() {
				collectCalls(value.Field(index), calls)
			}
		}
	}
}

func scannedCall(call *ast.CallExpression) (entity.ScannedCall, bool) {
	switch calleePath(call.Callee) {
	case "pm.test", "pm.test.skip":
		name, literal := literalText(firstArgument(call))
		return entity.ScannedCall{Kind: runcheckkind.Test, Name: name, Literal: literal}, true
	case "pm.sendRequest":
		method, url, literal := literalRequest(firstArgument(call))
		return entity.ScannedCall{Kind: runcheckkind.SendRequest, Method: method, URL: url, Literal: literal}, true
	default:
		return entity.ScannedCall{}, false
	}
}

func calleePath(expression ast.Expression) string {
	switch typed := expression.(type) {
	case *ast.Identifier:
		return typed.Name.String()
	case *ast.DotExpression:
		return calleePath(typed.Left) + "." + typed.Identifier.Name.String()
	default:
		return ""
	}
}

func firstArgument(call *ast.CallExpression) ast.Expression {
	if len(call.ArgumentList) == 0 {
		return nil
	}
	return call.ArgumentList[0]
}

func literalText(expression ast.Expression) (string, bool) {
	switch typed := expression.(type) {
	case *ast.StringLiteral:
		return typed.Value.String(), true
	case *ast.TemplateLiteral:
		if typed.Tag != nil || len(typed.Expressions) > 0 || len(typed.Elements) != 1 {
			return "", false
		}
		return typed.Elements[0].Parsed.String(), true
	default:
		return "", false
	}
}

func literalRequest(expression ast.Expression) (string, string, bool) {
	if url, literal := literalText(expression); literal {
		return "GET", url, true
	}
	object, isObject := expression.(*ast.ObjectLiteral)
	if !isObject {
		return "", "", false
	}
	method, url := "GET", ""
	for _, property := range object.Value {
		keyed, isKeyed := property.(*ast.PropertyKeyed)
		if !isKeyed || keyed.Computed {
			continue
		}
		switch key, _ := literalKey(keyed.Key); key {
		case "url":
			url = literalUrl(keyed.Value)
			if url == "" {
				return "", "", false
			}
		case "method":
			text, literal := literalText(keyed.Value)
			if !literal {
				return "", "", false
			}
			method = strings.ToUpper(text)
		}
	}
	return method, url, url != ""
}

func literalUrl(expression ast.Expression) string {
	if url, literal := literalText(expression); literal {
		return url
	}
	object, isObject := expression.(*ast.ObjectLiteral)
	if !isObject {
		return ""
	}
	for _, property := range object.Value {
		if keyed, isKeyed := property.(*ast.PropertyKeyed); isKeyed && !keyed.Computed {
			if key, _ := literalKey(keyed.Key); key == "raw" {
				raw, _ := literalText(keyed.Value)
				return raw
			}
		}
	}
	return ""
}

func literalKey(expression ast.Expression) (string, bool) {
	if identifier, isIdentifier := expression.(*ast.Identifier); isIdentifier {
		return identifier.Name.String(), true
	}
	return literalText(expression)
}
