package services

import (
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/util"
)

type AuthService struct {
	Repo *repository.UserRepository
}

func (s *AuthService) Login(email, password string) (*responses.UserLoginResponse, error) {
	user, err := s.Repo.GetUserByEmail(email)
	// users, err := s.Repo.GetUsers()
	// user := &users[0]
	if err != nil {
		return nil, errors.New("invalid email or password")
	}
	if err := util.CheckPasswordHash(password, user.PasswordHash); err != nil {
		return nil, errors.New("invalid email or password")
	}
	
	token, err := util.GenerateToken(user)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &responses.UserLoginResponse{
		Status:  "success",
		Message: "login successful",
		Token:   token,
	}, nil
}


