package services

import (

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
)

type UserService struct {
	Repo	*repository.UserRepository
}

func (s *UserService) ChangeProfile(studentID string, imageURL string) error {
	user, err := s.Repo.GetUserByStudentID(studentID)
	if (err != nil) {
		return err
	}

	utils.UploadProfile(user.StudentID, imageURL)

	user.ProfileImageURL = user.StudentID + ".png"
	err = s.Repo.UpdateUser(user)
	if (err != nil) {
		return err
	}
	
	return nil
}
