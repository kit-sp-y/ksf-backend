package requests

type CreateBoothRequest struct {
	Name string `json:"name" binding:"required"`
	Key  string `json:"key" binding:"required"`
}

type CreateBoothsRequest struct {
	Amount int `json:"amount" binding:"required,min=1,max=999"`
}

type AssignBoothToStoreRequest struct {
	BoothId string `json:"boothId" binding:"required"`
	StoreId string `json:"storeId" binding:"required"`
}

type AcceptBoothRequest struct {
	BoothId string `json:"boothId" binding:"required"`
	StoreId string `json:"storeId" binding:"required"`
}

type RejectBoothRequest struct {
	BoothId string `json:"boothId" binding:"required"`
}
