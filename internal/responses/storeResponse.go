package responses

type StoreHaveBoothResponse struct {
	Id          string         `json:"id"`
	Name        string         `json:"name"`
	IsSuspended bool           `json:"is_suspended"`
	ProductType string         `json:"product_type"`
	StoreType   string         `json:"store_type"`
	Booth       *BoothResponse `json:"booth"`
}

type StoreNoBoothResponse struct {
	Id          string         `json:"id"`
	Name        string         `json:"name"`
	IsSuspended bool           `json:"is_suspended"`
	ProductType string         `json:"product_type"`
	StoreType   string         `json:"store_type"`
	Booth       *BoothResponse `json:"booth,omitempty"`
}
