package services

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type StoreService struct {
    Repo *repository.StoreRepository
}

func (s *StoreService) GetStoresHaveBooth() ([]responses.StoreHaveBoothResponse, error) {
    modelStores, err := s.Repo.GetStoresHaveBooth()
    if err != nil {
        return nil, err
    }
    var stores []responses.StoreHaveBoothResponse
    for _, store := range modelStores {
        var boothResp *responses.BoothResponse
        if store.Booth != nil {
            boothResp = &responses.BoothResponse{
                Id:     store.Booth.Id,
                Name:   store.Booth.Name,
                Status: store.Booth.Status,
            }
        }

        var productTypeName, storeTypeName string
        if store.ProductType != nil {
            productTypeName = store.ProductType.Name
        }
        if store.StoreType != nil {
            storeTypeName = store.StoreType.Name
        }

        stores = append(stores, responses.StoreHaveBoothResponse{
            Id:              store.Id,
            Name:            store.Name,
            IsSuspended:     store.IsSuspended,
            ProductType:     productTypeName,
            StoreType:       storeTypeName,
            Image: &store.Image,
            Booth:           boothResp,
        })
    }
    return stores, nil
}

func (s *StoreService) GetStoresNoBooth() ([]responses.StoreNoBoothResponse, error) {
    modelStores, err := s.Repo.GetStoresNoBooth()
    if err != nil {
        return nil, err
    }
    var stores []responses.StoreNoBoothResponse
    for _, store := range modelStores {
        var productTypeName, storeTypeName string
        if store.ProductType != nil {
            productTypeName = store.ProductType.Name
        }
        if store.StoreType != nil {
            storeTypeName = store.StoreType.Name
        }

        stores = append(stores, responses.StoreNoBoothResponse{
            Id:              store.Id,
            Name:            store.Name,
            IsSuspended:     store.IsSuspended,
            ProductType:     productTypeName,
            StoreType:       storeTypeName,
            Image: &store.Image,
            Booth:           nil, 
        })
    }
    return stores, nil
}