package application

import (
	"sync"

	"github.com/brienze1/xenon/internal/application/adapter"
	"github.com/brienze1/xenon/internal/application/service"
	"github.com/brienze1/xenon/internal/infra/dependency/integration"
)

var suggestItemVariablesOnce sync.Once
var suggestItemVariablesInstance adapter.SuggestItemVariablesService

func GetSuggestItemVariablesService() adapter.SuggestItemVariablesService {
	if suggestItemVariablesInstance == nil {
		suggestItemVariablesOnce.Do(func() {
			suggestItemVariablesInstance = service.NewSuggestItemVariablesService(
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
	return suggestItemVariablesInstance
}
