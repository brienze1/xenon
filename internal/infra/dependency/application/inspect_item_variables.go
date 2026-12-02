package application

import (
	"sync"

	"github.com/brienze1/xenon/internal/application/adapter"
	"github.com/brienze1/xenon/internal/application/service"
	"github.com/brienze1/xenon/internal/infra/dependency/integration"
)

var inspectItemVariablesOnce sync.Once
var inspectItemVariablesInstance adapter.InspectItemVariablesService

func GetInspectItemVariablesService() adapter.InspectItemVariablesService {
	if inspectItemVariablesInstance == nil {
		inspectItemVariablesOnce.Do(func() {
			inspectItemVariablesInstance = service.NewInspectItemVariablesService(
				integration.GetRegistryPersistence(),
				integration.GetTreePersistence(),
				integration.GetWorkspacePersistence(),
				integration.GetEnvironmentPersistence(),
				integration.GetLocalVariablesPersistence(),
				integration.GetVaultPersistence(),
				integration.GetDynamicValuesWebservice(),
			)
		})
	}
	return inspectItemVariablesInstance
}
