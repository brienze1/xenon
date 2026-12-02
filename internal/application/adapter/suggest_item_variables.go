package adapter

import (
	"context"

	"github.com/brienze1/xenon/internal/domain/entity"
)

type SuggestItemVariablesService interface {
	Suggest(ctx context.Context, localId, itemId, prefix string) ([]entity.VariableSuggestion, error)
}
