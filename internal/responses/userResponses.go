package responses


type LoginResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
}
type UserResponse struct {
    Id         string  `json:"id"`
    StudentID   string  `json:"student_id"`
    Email       string  `json:"email"`
    Name        string  `json:"name"`
    PhoneNumber string  `json:"phone_number"`
    Year        int     `json:"year"`
    DepartmentID *string `json:"department_id"`
}