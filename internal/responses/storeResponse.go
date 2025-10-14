package responses

type StoreHaveBoothResponse struct {
	Id          string         `json:"id"`
	Name        string         `json:"name"`
	IsSuspended bool           `json:"is_suspended"`
	IsRandomed  bool           `json:"is_randomed"`
	ProductType string         `json:"product_type"`
	StoreType   string         `json:"store_type"`
	Image       *string        `json:"image,omitempty"`
	Booth       *BoothResponse `json:"booth"`
}

type StoreNoBoothResponse struct {
	Id          string         `json:"id"`
	Name        string         `json:"name"`
	IsSuspended bool           `json:"is_suspended"`
	IsRandomed  bool           `json:"is_randomed"`
	ProductType string         `json:"product_type"`
	StoreType   string         `json:"store_type"`
	Image       *string        `json:"image,omitempty"`
	Booth       *BoothResponse `json:"booth,omitempty"`
}

type CreateStoreResponse struct {
	Id            string  `json:"id"`
	Name          string  `json:"name"`
	StoreTypeId   *string `json:"store_type_id"`
	ProductTypeId *string `json:"product_type_id"`
}

type StoreResponse struct {
	Id            string         `json:"id"`
	CreatedAt     string         `json:"created_at"`
	UpdatedAt     string         `json:"updated_at"`
	DeletedAt     *string        `json:"deleted_at,omitempty"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Location      string         `json:"location"`
	Image         string         `json:"image"`
	IsSuspended   bool           `json:"is_suspended"`
	IsRandomed    bool           `json:"is_randomed"`
	ProductTypeId *string        `json:"product_type_id"`
	ProductType   *string        `json:"product_type,omitempty"`
	StoreTypeId   *string        `json:"store_type_id"`
	StoreType     *string        `json:"store_type,omitempty"`
	Booth         *BoothResponse `json:"booth,omitempty"`
	Users         []UserResponse `json:"users,omitempty"`
}
