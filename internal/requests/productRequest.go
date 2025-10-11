package requests

type ProductRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	ImageURL    string `json:"image_url"`
	StoreId     *string  `json:"store_id" binding:"required"`
}