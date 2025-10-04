package requests

type CreateDepartmentRequest struct {
	Name          string `json:"name" binding:"required"`
	DepartmentCode string `json:"departmentCode" binding:"required"`
	FacultiesId    string `json:"facultiesId" binding:"required"`
}

type EditDepartmentRequest struct {
	Id             string `json:"id" binding:"required"`
	Name          string `json:"name" binding:"required"`
	DepartmentCode string `json:"departmentCode" binding:"required"`
	FacultiesId    string `json:"facultiesId" binding:"required"`
}
