package responses

type NotificationCreateResponse struct {
	Message string `json:"message"`
}

type NotificationResponse struct {
	Id        string  `json:"id"`
	CreatedAt string  `json:"createdAt"`
	Message   string  `json:"message"`
	Title     string  `json:"title"`
	IsRead    bool    `json:"isRead"`
	Image     string  `json:"image,omitempty"`
	UserId    *string `json:"userId,omitempty"`
	Type      string  `json:"type"`
	StoreId   *string `json:"storeId,omitempty"`
}
