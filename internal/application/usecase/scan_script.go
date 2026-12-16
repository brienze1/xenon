package usecase

import (
	"context"

	"github.com/brienze1/xenon/internal/domain/entity"
)

type ScanScript interface {
	Scan(ctx context.Context, script entity.ScriptRef, scope entity.ScriptContext) entity.ScriptScan
}
