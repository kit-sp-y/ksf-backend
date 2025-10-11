package responses

type LoginResponse struct {
	Status      string        `json:"status"`
	Message     string        `json:"message"`
	AccessToken string        `json:"access_token"`
	User        *UserResponse `json:"user,omitempty"`
}
type UserResponse struct {
	Id              string  `json:"id"`
	StudentID       string  `json:"student_id"`
	Email           string  `json:"email"`
	Name            string  `json:"name"`
	PhoneNumber     string  `json:"phone_number"`
	Year            int     `json:"year"`
	Department      string  `json:"department"`
	Role            string  `json:"role"`
	Faculty         string  `json:"faculty"`
	ProfileImageURL string  `json:"profile_image_url"`
	StoreId         *string `json:"store_id,omitempty"`
}

type ShowUserResponse struct {
	Id              string `json:"id"`
	StudentID       string `json:"student_id"`
	Name            string `json:"name"`
	Department      string `json:"department"`
	Faculty         string `json:"faculty"`
	Year            int    `json:"year"`
	ProfileImageURL string `json:"profile_image_url"`
	Role            string `json:"role"`
}

type MemberResponse struct {
	Users []ShowUserResponse `json:"users"`
}
