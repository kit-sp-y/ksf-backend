package requests

type CreateMapRequest struct {
	Title string `json:"title" binding:"required"`
	Image string `json:"image" binding:"required"`
}

type UpdateMapRequest struct {
	Title *string `json:"title"`
	Image *string `json:"image"`
}

type DeleteMapRequest struct {
	Id string `json:"id" binding:"required,uuid"`
}

type DeleteAllMapRequest struct{}
