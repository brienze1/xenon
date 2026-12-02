package service

import (
	"context"

	"github.com/brienze1/xenon/internal/application/adapter"
	"github.com/brienze1/xenon/internal/application/usecase"
	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/pkg/logger"
)

type suggestItemVariables struct {
	findWorkspaceRegistry usecase.FindWorkspaceRegistry
	listDynamicValueNames usecase.ListDynamicValueNames
	variables             requestVariables
}

func NewSuggestItemVariablesService(
	findWorkspaceRegistry usecase.FindWorkspaceRegistry,
	findTreeItem usecase.FindTreeItem,
	loadWorkspace usecase.LoadWorkspace,
	findEnvironment usecase.FindEnvironment,
	findLocalVariables usecase.FindLocalVariables,
	findVault usecase.FindVault,
	listDynamicValueNames usecase.ListDynamicValueNames,
) adapter.SuggestItemVariablesService {
	return &suggestItemVariables{
		findWorkspaceRegistry: findWorkspaceRegistry,
		listDynamicValueNames: listDynamicValueNames,
		variables: requestVariables{
			findTreeItem:       findTreeItem,
			loadWorkspace:      loadWorkspace,
			findEnvironment:    findEnvironment,
			findLocalVariables: findLocalVariables,
			findVault:          findVault,
		},
	}
}

func (s *suggestItemVariables) Suggest(ctx context.Context, localId, itemId, prefix string) ([]entity.VariableSuggestion, error) {
	logger.Info(ctx, "Started", map[string]any{"localId": localId, "itemId": itemId, "prefix": prefix})

	workspace, err := s.findWorkspaceRegistry.FindWorkspace(ctx, localId)
	if err != nil {
		return nil, err
	}
	scopes, err := s.variables.loadItem(ctx, localId, workspace.Path, itemId)
	if err != nil {
		return nil, err
	}
	suggestions := usecase.SuggestVariables(scopes.context, s.listDynamicValueNames.Names(ctx), prefix)

	logger.Info(ctx, "Finished", map[string]any{"localId": localId, "itemId": itemId, "prefix": prefix, "result": suggestions})
	return suggestions, nil
}
