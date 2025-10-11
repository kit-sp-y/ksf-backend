package requests

type LoginRequest struct {
	Email string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}
type RegisterRequest struct {
	StudentID   string  `json:"student_id"`
	Email       string  `json:"email"`
	Name        string  `json:"name"`
	PasswordHash    string  `json:"password"`
	PhoneNumber string  `json:"phone_number"`
	Year        int     `json:"year"`
	DepartmentID *string `json:"department_id"`
}
type ChangeProfileRequest struct {
	ImageURL    string `json:"image_url"`
}
type AddUserToStoreRequest struct {
	Email string `json:"email"`
}
type RemoveUserFromStoreRequest struct {
	Id 		string `json:"id"`
}