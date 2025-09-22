package responses

import "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"

type BoothResponse struct {
    Id     string `json:"id"`
    Name   string `json:"name"`
	Status models.Status `json:"status"`
}