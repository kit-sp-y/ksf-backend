package responses

type ProductResponse struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	StoreId     *string `json:"store_id"`
}

type ProductWithStoreResponse struct {
	Id          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Price       float64           `json:"price"`
	ImageURL    string            `json:"image_url"`
	Store       *ProductStoreInfo `json:"store"`
}

type ProductStoreInfo struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	StoreType   string  `json:"store_type"`
	ProductType string  `json:"product_type"`
	Image       *string `json:"profile_image_url,omitempty"`
}
