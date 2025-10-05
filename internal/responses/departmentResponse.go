package responses

type DepartmentResponse struct {
	Id             string `json:"id"`
	Name           string `json:"name"`
	DepartmentCode string `json:"departmentCode"`
}

type DepartmentCreateResponse struct {
	Message string `json:"message"`
}


type DepartmentEditResponse struct {
	Message string `json:"message"`
}