package usecase

import "github.com/brienze1/xenon/internal/domain/entity"

// InspectAuthVariables reports every reference in the fields of the auth's active type, named as a request's auth fields are.
func InspectAuthVariables(auth entity.Auth, context entity.VariableContext, dynamicNames []string) entity.VariableInspection {
	return inspectFields(auth.OwnFields(), context, dynamicNames)
}
