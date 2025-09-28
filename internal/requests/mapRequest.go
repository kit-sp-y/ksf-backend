package requests	

type CreateMapRequest struct {
	Title string `json:"title" binding:"required"`
	Image string `json:"image" binding:"required"`
}
