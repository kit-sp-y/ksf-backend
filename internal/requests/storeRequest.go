package requests

type CreateStoreRequest struct {
	Name          string  `json:"name" binding:"required"`
	StoreTypeId   *string `json:"store_type_id"`
	ProductTypeId *string `json:"product_type_id"`
	Key         string  `json:"key" binding:"required"`
	UserId string `json:"user_id" binding:"required"`
}

type UpdateStoreSuspensionRequest struct {
	IsSuspended bool `json:"is_suspended"`
}

type GetAllStoresRequest struct {
    IsSuspended  *bool    `json:"is_suspended"`
    StoreTypes   []string `json:"store_types"`
    ProductTypes []string `json:"product_types"`
}

type ChangeStoreProfileRequest struct {
	ImageURL    string `json:"image_url"`
}