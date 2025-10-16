package requests

type CreateNotificationRequest struct {
	Message string  `json:"message" binding:"required"`
	Title   string  `json:"title" binding:"required"`
	Image   string `json:"image"`
	UserId  *string `json:"user_id" binding:"omitempty,uuid"`
	StoreId *string `json:"store_id" binding:"omitempty,uuid"`
	Type    string  `json:"type" binding:"required,oneof=ReadOnly Action"`
}
