package mappers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

func ToProductResponse(product *models.Product) *responses.ProductResponse {
	if product == nil {
		return nil
	}
	return &responses.ProductResponse{
		Id:          product.Id,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		ImageURL:    product.ImageURL,
		StoreId:     product.StoreId,
	}
}

func ToProductWithStoreResponse(product *models.Product) *responses.ProductWithStoreResponse {
	if product == nil {
		return nil
	}

	var storeInfo *responses.ProductStoreInfo
	if product.Store != nil {
		var storeTypeName, productTypeName string
		if product.Store.StoreType != nil {
			storeTypeName = product.Store.StoreType.Name
		}
		if product.Store.ProductType != nil {
			productTypeName = product.Store.ProductType.Name
		}

		storeInfo = &responses.ProductStoreInfo{
			Id:          product.Store.Id,
			Name:        product.Store.Name,
			StoreType:   storeTypeName,
			ProductType: productTypeName,
			Image:       &product.Store.Image,
		}
	}

	return &responses.ProductWithStoreResponse{
		Id:          product.Id,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		ImageURL:    product.ImageURL,
		Store:       storeInfo,
	}
}
