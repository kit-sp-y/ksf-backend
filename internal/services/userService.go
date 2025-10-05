package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

func (s *UserService) ChangeProfile(id string, imageURL string) error {
	user, err := s.Repo.GetUserByID(id)
	if err != nil {
		return err
	}

	user.ProfileImageURL = imageURL
	err = s.Repo.UpdateUser(user)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) GetMemberFromStore(storeId string) (*responses.MemberResponse, error) {
	users, err := s.Repo.GetUsersByStoreID(storeId)
	if err != nil {
		return nil, err
	}
	var members []responses.ShowUserResponse
	for _, user := range users {
		members = append(members,
			responses.ShowUserResponse{
				Id:              user.Id,
				StudentID:       user.StudentID,
				Name:            user.Name,
				Department:      user.Department.Name,
				Faculty:         user.Department.Faculties.Name,
				Year:            user.Year,
				ProfileImageURL: user.ProfileImageURL,
				Role:            string(user.Role),
			},
		)
	}
	membersResponse := &responses.MemberResponse{
		Users: members,
	}

	return membersResponse, nil
}
