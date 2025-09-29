package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services/mappers"
)

type ProductService struct {
	Repo *repository.ProductRepository
}

func (s *ProductService) GetProductsByStoreId(storeId string) ([]responses.ProductResponse, error) {
	modelProducts, err := s.Repo.GetProductsByStoreId(storeId)
	if err != nil {
		return nil, err
	}

	var products []responses.ProductResponse
	for _, product := range modelProducts {
		productResp := mappers.ToProductResponse(&product)
		if productResp != nil {
			products = append(products, *productResp)
		}
	}
	return products, nil
}

func (s *ProductService) GetProductById(id string) (*responses.ProductWithStoreResponse, error) {
	product, err := s.Repo.GetProductById(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, nil
	}

	return mappers.ToProductWithStoreResponse(product), nil
}
