package builders

import (
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
)

type ProductBuilder struct {
	product *models.Product
}

func NewProductBuilder() *ProductBuilder {
	return &ProductBuilder{
		product: &models.Product{
			Id:        utils.GenerateUUID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
}

func (b *ProductBuilder) WithId(id string) *ProductBuilder {
	b.product.Id = id
	return b
}

func (b *ProductBuilder) WithName(name string) *ProductBuilder {
	b.product.Name = name
	return b
}

func (b *ProductBuilder) WithDescription(description string) *ProductBuilder {
	b.product.Description = description
	return b
}

func (b *ProductBuilder) WithPrice(price float64) *ProductBuilder {
	b.product.Price = price
	return b
}

func (b *ProductBuilder) WithImageURL(imageURL string) *ProductBuilder {
	b.product.ImageURL = imageURL
	return b
}

func (b *ProductBuilder) WithStoreId(storeId *string) *ProductBuilder {
	b.product.StoreId = storeId
	return b
}

func (b *ProductBuilder) WithStore(store *models.Store) *ProductBuilder {
	b.product.Store = store
	return b
}

func (b *ProductBuilder) WithCreatedAt(createdAt time.Time) *ProductBuilder {
	b.product.CreatedAt = createdAt
	return b
}

func (b *ProductBuilder) WithUpdatedAt(updatedAt time.Time) *ProductBuilder {
	b.product.UpdatedAt = updatedAt
	return b
}

func (b *ProductBuilder) Build() *models.Product {
	return b.product
}

func (b *ProductBuilder) Reset() *ProductBuilder {
	b.product = &models.Product{
		Id:        utils.GenerateUUID(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return b
}
