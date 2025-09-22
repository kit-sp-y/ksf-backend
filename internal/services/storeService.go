package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type StoreService struct {
	Repo *repository.StoreRepository
}

func (s *StoreService) GetStoresHaveBooth() ([]responses.StoreWithBoothResponse, error) {
	modelStores, err := s.Repo.GetStoresHaveBooth()
	if err != nil {
		return nil, err
	}
	var stores []responses.StoreWithBoothResponse
	for _, store := range modelStores {
		var boothResp *responses.BoothResponse
		if store.Booth != nil {
			boothResp = &responses.BoothResponse{
				Id:     store.Booth.Id,
				Name:   store.Booth.Name,
				Status: responses.Status(store.Booth.Status),
			}
		}

		var productTypeName, storeTypeName string
		if store.ProductType != nil {
			productTypeName = store.ProductType.Name
		}
		if store.StoreType != nil {
			storeTypeName = store.StoreType.Name
		}

		stores = append(stores, responses.StoreWithBoothResponse{
			Id:          store.Id,
			Name:        store.Name,
			IsSuspended: store.IsSuspended,
			ProductType: productTypeName,
			StoreType:   storeTypeName,
			Booth:       boothResp,
		})
	}
	return stores, nil
}

func (s *StoreService) GetStoresNoBooth() ([]responses.StoreWithBoothResponse, error) {
	modelStores, err := s.Repo.GetStoresNoBooth()
	if err != nil {
		return nil, err
	}
	var stores []responses.StoreWithBoothResponse
	for _, store := range modelStores {
		var boothResp *responses.BoothResponse
		if store.Booth != nil {
			boothResp = &responses.BoothResponse{
				Id:     store.Booth.Id,
				Name:   store.Booth.Name,
				Status: responses.Status(store.Booth.Status),
			}
		}

		var productTypeName, storeTypeName string
		if store.ProductType != nil {
			productTypeName = store.ProductType.Name
		}

		if store.StoreType != nil {
			storeTypeName = store.StoreType.Name
		}

		stores = append(stores, responses.StoreWithBoothResponse{
			Id:          store.Id,
			Name:        store.Name,
			IsSuspended: store.IsSuspended,
			ProductType: productTypeName,
			StoreType:   storeTypeName,
			Booth:       boothResp,
		})
	}
	return stores, nil
}
