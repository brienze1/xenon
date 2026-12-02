package adapter

import (
	"context"

	"github.com/brienze1/xenon/internal/domain/entity"
)

type InspectItemVariablesService interface {
	Inspect(ctx context.Context, localId, itemId string, auth entity.Auth) (*entity.VariableInspection, error)
}
