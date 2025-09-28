package services

import (

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
)

type UserService struct {
	Repo	*repository.UserRepository
}

func (s *UserService) ChangeProfile(id string, imageURL string) error {
	user, err := s.Repo.GetUserByID(id)
	if (err != nil) {
		return err
	}

	user.ProfileImageURL = imageURL
	err = s.Repo.UpdateUser(user)
	if (err != nil) {
		return err
	}
	
	return nil
}
