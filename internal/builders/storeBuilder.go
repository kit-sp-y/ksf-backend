package builders

import (
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
)

type StoreBuilder struct {
	store *models.Store
}

func NewStoreBuilder() *StoreBuilder {
	return &StoreBuilder{
		store: &models.Store{
			Id:          utils.GenerateUUID(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			IsSuspended: false,
			IsRandomed:  false,
		},
	}
}

func (b *StoreBuilder) WithId(id string) *StoreBuilder {
	b.store.Id = id
	return b
}

func (b *StoreBuilder) WithName(name string) *StoreBuilder {
	b.store.Name = name
	return b
}

func (b *StoreBuilder) WithDescription(description string) *StoreBuilder {
	b.store.Description = description
	return b
}

func (b *StoreBuilder) WithLocation(location string) *StoreBuilder {
	b.store.Location = location
	return b
}

func (b *StoreBuilder) WithImage(image string) *StoreBuilder {
	b.store.Image = image
	return b
}

func (b *StoreBuilder) WithIsSuspended(isSuspended bool) *StoreBuilder {
	b.store.IsSuspended = isSuspended
	return b
}

func (b *StoreBuilder) WithIsRandomed(isRandomed bool) *StoreBuilder {
	b.store.IsRandomed = isRandomed
	return b
}

func (b *StoreBuilder) WithProductTypeId(productTypeId *string) *StoreBuilder {
	b.store.ProductTypeId = productTypeId
	return b
}

func (b *StoreBuilder) WithStoreTypeId(storeTypeId *string) *StoreBuilder {
	b.store.StoreTypeId = storeTypeId
	return b
}

func (b *StoreBuilder) WithProductType(productType *models.ProductType) *StoreBuilder {
	b.store.ProductType = productType
	return b
}

func (b *StoreBuilder) WithStoreType(storeType *models.StoreType) *StoreBuilder {
	b.store.StoreType = storeType
	return b
}

func (b *StoreBuilder) WithBooth(booth *models.Booth) *StoreBuilder {
	b.store.Booth = booth
	return b
}

func (b *StoreBuilder) WithUsers(users []models.User) *StoreBuilder {
	b.store.Users = users
	return b
}

func (b *StoreBuilder) WithCreatedAt(createdAt time.Time) *StoreBuilder {
	b.store.CreatedAt = createdAt
	return b
}

func (b *StoreBuilder) WithUpdatedAt(updatedAt time.Time) *StoreBuilder {
	b.store.UpdatedAt = updatedAt
	return b
}

func (b *StoreBuilder) Build() *models.Store {
	return b.store
}

func (b *StoreBuilder) Reset() *StoreBuilder {
	b.store = &models.Store{
		Id:          utils.GenerateUUID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsSuspended: false,
		IsRandomed:  false,
	}
	return b
}
