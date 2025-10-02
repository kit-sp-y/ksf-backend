package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services/mappers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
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

func (s *ProductService) CreateProduct(req *requests.ProductRequest) (*responses.ProductResponse, error) {
	product := &models.Product{
		Id:		  	 utils.GenerateUUID(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		ImageURL:    req.ImageURL,
		StoreId:     req.StoreId,
	}
	err := s.Repo.CreateProduct(product)
	if err != nil {
		return nil, err
	}
	return mappers.ToProductResponse(product), nil
}

func (s *ProductService) UpdateProduct(id string, req *requests.ProductRequest) (*responses.ProductResponse, error) {
	product, err := s.Repo.GetProductById(id)
	if err != nil {
		return nil, err
	}
	
	err = s.Repo.UpdateProduct(product)
	if err != nil {
		return nil, err
	}
	return mappers.ToProductResponse(product), nil
}

func (s *ProductService) DeleteProduct(id string) error {
	return s.Repo.DeleteProduct(id)
}