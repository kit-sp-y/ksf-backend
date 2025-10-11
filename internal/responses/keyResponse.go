package responses

type KeyResponse struct {
	Id            string `json:"id"`
	Value         string `json:"value"`
	IsUsed       bool   `json:"is_used"`
	IsUseByStore *string `json:"is_use_by_store"`
}
