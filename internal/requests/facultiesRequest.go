package requests

type CreateFacultiesRequest struct {
	Name          string `json:"name" binding:"required"`
	FacultiesCode string `json:"facultiesCode" binding:"required"`
}

type EditFacultiesRequest struct {
	Name          string `json:"name" binding:"required"`
	FacultiesCode string `json:"facultiesCode" binding:"required"`
}