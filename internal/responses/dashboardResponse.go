package responses

type ProductTypePercentResponse struct {
	ProductType string `json:"product_type"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
	Percent float64 `json:"percent"`
}
