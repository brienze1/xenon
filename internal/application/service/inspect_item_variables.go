package service

import (
	"context"

	"github.com/brienze1/xenon/internal/application/adapter"
	"github.com/brienze1/xenon/internal/application/usecase"
	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/pkg/logger"
)

type inspectItemVariables struct {
	findWorkspaceRegistry usecase.FindWorkspaceRegistry
	listDynamicValueNames usecase.ListDynamicValueNames
	variables             requestVariables
}

func NewInspectItemVariablesService(
	findWorkspaceRegistry usecase.FindWorkspaceRegistry,
	findTreeItem usecase.FindTreeItem,
	loadWorkspace usecase.LoadWorkspace,
	findEnvironment usecase.FindEnvironment,
	findLocalVariables usecase.FindLocalVariables,
	findVault usecase.FindVault,
	listDynamicValueNames usecase.ListDynamicValueNames,
) adapter.InspectItemVariablesService {
	return &inspectItemVariables{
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

func (i *inspectItemVariables) Inspect(ctx context.Context, localId, itemId string, auth entity.Auth) (*entity.VariableInspection, error) {
	logger.Info(ctx, "Started", map[string]any{"localId": localId, "itemId": itemId, "auth": auth})

	workspace, err := i.findWorkspaceRegistry.FindWorkspace(ctx, localId)
	if err != nil {
		return nil, err
	}
	scopes, err := i.variables.loadItem(ctx, localId, workspace.Path, itemId)
	if err != nil {
		return nil, err
	}
	inspection := usecase.InspectAuthVariables(auth, scopes.context, i.listDynamicValueNames.Names(ctx))

	logger.Info(ctx, "Finished", map[string]any{"localId": localId, "itemId": itemId, "auth": auth, "result": inspection})
	return &inspection, nil
}
