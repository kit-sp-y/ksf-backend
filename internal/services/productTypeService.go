package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
)

type ProductTypeService struct {
	Repo *repository.ProductTypeRepository
}

func NewProductTypeService(repo *repository.ProductTypeRepository) *ProductTypeService {
	return &ProductTypeService{
		Repo: repo,
	}
}

func (s *ProductTypeService) GetProductTypes() ([]responses.ProductTypeResponse, error) {
	productTypes, err := s.Repo.GetProductTypes()
	if err != nil {
		return nil, err
	}

	var response []responses.ProductTypeResponse
	for _, pt := range productTypes {
		response = append(response, responses.ProductTypeResponse{
			Id:   pt.Id,
			Name: pt.Name,
		})
	}

	return response, nil
}

func (s *ProductTypeService) DeleteProductType(id string, reason string) error {
	return s.Repo.DeleteProductType(id)
}

func (s *ProductTypeService) UpdateProductType(id string, name string) error {
	return s.Repo.UpdateProductType(id, name)
}

func (s *ProductTypeService) CreateProductType(name string) (*responses.ProductTypeResponse, error) {
	productType := &models.ProductType{
		Id:   utils.GenerateUUID(),
		Name: name,
	}
	if err := s.Repo.CreateProductType(productType); err != nil {
		return nil, err
	}

	return &responses.ProductTypeResponse{
		Id:   productType.Id,
		Name: productType.Name,
	}, nil
}