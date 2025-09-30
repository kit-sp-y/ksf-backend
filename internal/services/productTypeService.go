package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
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



func (s *ProductTypeService) UpdateProductType(id string, name string) error {
	return s.Repo.UpdateProductType(id, name)
}
