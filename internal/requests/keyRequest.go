package requests

type CreateKeysRequest struct {
	Amount int `json:"amount" binding:"required,min=1,max=999"`
}