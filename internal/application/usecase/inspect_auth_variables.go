package usecase

import "github.com/brienze1/xenon/internal/domain/entity"

// InspectAuthVariables reports only the references in the fields of the auth's active type.
func InspectAuthVariables(auth entity.Auth, context entity.VariableContext, dynamicNames []string) entity.VariableInspection {
	return inspectFields(auth.OwnFields(), context, dynamicNames)
}
