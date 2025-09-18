package responses


type LoginResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Token  string `json:"token"`
	
}
type UserResponse struct {
    ID          string  `json:"id"`
    StudentID   string  `json:"student_id"`
    Email       string  `json:"email"`
    Name        string  `json:"name"`
    PhoneNumber string  `json:"phone_number"`
    Year        int     `json:"year"`
    DepartmentID *string `json:"department_id"`
}