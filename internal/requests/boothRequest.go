package requests

type CreateBoothRequest struct {
	Name string `json:"name" binding:"required"`
	Key  string `json:"key" binding:"required"`
}

type CreateBoothsRequest struct {
	Amount int `json:"amount" binding:"required,min=1,max=999"`
}
