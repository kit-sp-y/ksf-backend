package requests

type RegisterRequest struct {
	StudentID   string  `json:"student_id" validate:"required"`
	Email       string  `json:"email" validate:"required,email"`
	Name        string  `json:"name" validate:"required"`
	PasswordHash    string  `json:"password" validate:"required,min=6"`
	PhoneNumber string  `json:"phone_number" validate:"required"`
	Year        int     `json:"year" validate:"required"`
	DepartmentID *string `json:"department_id"`
}