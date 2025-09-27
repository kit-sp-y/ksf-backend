package requests

type CreateStoreRequest struct {
	Name        string  `json:"name" binding:"required"`
	StoreTypeId   *string `json:"store_type_id"`
	ProductTypeId *string `json:"product_type_id"`
	Key         string  `json:"key" binding:"required"`
}