package requests

type CreateStoreRequest struct {
	Name          string  `json:"name" binding:"required"`
	StoreTypeId   *string `json:"store_type_id"`
	ProductTypeId *string `json:"product_type_id"`
	Key           string  `json:"key" binding:"required"`
	UserId        string  `json:"user_id" binding:"required"`
}

type UpdateStoreSuspensionRequest struct {
	IsSuspended bool   `json:"is_suspended"`
	Reason      string `json:"reason"`
}

type UpdateStoreRandomedRequest struct {
	IsRandomed bool `json:"is_randomed"`
}

type GetAllStoresRequest struct {
	IsSuspended  *bool    `json:"is_suspended"`
	StoreTypes   []string `json:"store_types"`
	ProductTypes []string `json:"product_types"`
}


type UpdateStoreRequest struct {
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	ProductTypeId *string `json:"product_type_id"`
	StoreTypeId   *string `json:"store_type_id"`
	ImageURL      *string  `json:"image_url"`
}

