package dto

import "github.com/brienze1/xenon/internal/domain/entity"

type InspectItemVariables struct {
	LocalId string `json:"local_id" validate:"required,not_blank"`
	ItemId  string `json:"item_id" validate:"required,not_blank"`
	Auth    Auth   `json:"auth"`
}

func (i *InspectItemVariables) ToEntity() entity.Auth {
	return i.Auth.ToEntity()
}

func (i InspectItemVariables) LogValue() any {
	return map[string]any{"local_id": i.LocalId, "item_id": i.ItemId, "auth": i.ToEntity().LogValue()}
}
