package sandbox

import (
	"context"
	"fmt"
	"strings"

	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/parser"

	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/pkg/logger"
)

// Scan lists the pm.test and pm.sendRequest calls a script reaches, in the order it makes them, following the text it
// evaluates from the scope's variables; a script that does not parse has none.
func (w *scriptRunnerWebservice) Scan(ctx context.Context, script entity.ScriptRef, scope entity.ScriptContext) entity.ScriptScan {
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
	follower := newScriptFollower(scope)
	followSafely(ctx, follower, program)
	scan.Calls = follower.calls

	logger.Debug(ctx, "Finished", map[string]any{"script": script.Label(), "calls": len(scan.Calls)})
	return scan
}

func followSafely(ctx context.Context, follower *scriptFollower, program *ast.Program) {
	defer func() {
		if recovered := recover(); recovered != nil {
			logger.Warn(ctx, fmt.Errorf("%v", recovered), "Script not followed to its end")
		}
	}()
	follower.follow(program)
}
