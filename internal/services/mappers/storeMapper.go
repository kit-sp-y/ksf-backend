package mappers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

func ToStoreResponse(store *models.Store) *responses.CreateStoreResponse {
	if store == nil {
		return nil
	}
	return &responses.CreateStoreResponse{
		Id:          store.Id,
		Name:        store.Name,
		StoreTypeId: store.StoreTypeId,
		ProductTypeId: store.ProductTypeId,
	}
}
func FromStoreToModel(store *models.Store) (*models.Store, error) {
	if store == nil {
		return nil, nil
	}

	return &models.Store{
		Id:          store.Id,
		Name:        store.Name,
		StoreTypeId: store.StoreTypeId,
		ProductTypeId: store.ProductTypeId,
	}, nil
}