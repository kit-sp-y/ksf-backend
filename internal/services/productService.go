package services

import (
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/builders"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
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

func (s *ProductService) CreateProduct(req *requests.ProductRequest) (*responses.ProductResponse, error) {
	// ใช้ Builder Pattern สร้าง Product
	product := builders.NewProductBuilder().
		WithName(req.Name).
		WithDescription(req.Description).
		WithPrice(req.Price).
		WithImageURL(req.ImageURL).
		WithStoreId(req.StoreId).
		Build()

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

	// เริ่มต้น Builder จาก Product เดิม
	builder := builders.NewProductBuilder().
		WithId(product.Id).
		WithName(product.Name).
		WithDescription(product.Description).
		WithPrice(product.Price).
		WithImageURL(product.ImageURL).
		WithStoreId(product.StoreId).
		WithCreatedAt(product.CreatedAt)

	// อัพเดทเฉพาะฟิลด์ที่มีการเปลี่ยนแปลง
	if req.Name != "" {
		builder = builder.WithName(req.Name)
	}
	if req.Description != "" {
		builder = builder.WithDescription(req.Description)
	}
	if req.Price != 0 {
		builder = builder.WithPrice(req.Price)
	}
	if req.ImageURL != "" {
		builder = builder.WithImageURL(req.ImageURL)
	}
	if req.StoreId != nil {
		builder = builder.WithStoreId(req.StoreId)
	}

	// สร้าง Product ที่อัพเดทแล้วพร้อมเวลาที่แก้ไข
	updatedProduct := builder.WithUpdatedAt(time.Now()).Build()

	err = s.Repo.UpdateProduct(updatedProduct)
	if err != nil {
		return nil, err
	}
	return &responses.ProductResponse{
		Id:          id,
		Name:        updatedProduct.Name,
		Description: updatedProduct.Description,
		Price:       updatedProduct.Price,
		ImageURL:    updatedProduct.ImageURL,
		StoreId:     updatedProduct.StoreId,
	}, nil
}

func (s *ProductService) DeleteProduct(id string) error {
	return s.Repo.DeleteProduct(id)
}
