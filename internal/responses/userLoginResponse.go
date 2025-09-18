package responses

type UserLoginResponse struct {
	Status string `json:"status"`
	Message string `json:"message"`
	Token  string `json:"token"`
	
}