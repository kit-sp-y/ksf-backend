package requests

type RegisterRequest struct {
	StudentID   string  `json:"student_id"`
	Email       string  `json:"email"`
	Name        string  `json:"name"`
	PasswordHash    string  `json:"password"`
	PhoneNumber string  `json:"phone_number"`
	Year        int     `json:"year"`
	DepartmentID *string `json:"department_id"`
}