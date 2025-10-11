package mappers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/google/uuid"
)

func ToUserResponse(user *models.User) *responses.UserResponse {
	if user == nil {
		return nil
	}
	var departmentName, facultyName string
	if user.Department != nil {
		departmentName = user.Department.Name
		if user.Department.Faculties != nil {
			facultyName = user.Department.Faculties.Name
		}
	}

	return &responses.UserResponse{
		Id:              user.Id,
		StudentID:       user.StudentID,
		Email:           user.Email,
		Name:            user.Name,
		PhoneNumber:     user.PhoneNumber,
		Year:            user.Year,
		Department:      departmentName,
		Role:            string(user.Role),
		Faculty:         facultyName,
		ProfileImageURL: user.ProfileImageURL,
		StoreId:         user.StoreId,
	}
}

func FromUserToModel(user *models.User) (*models.User, error) {
	if user == nil {
		return nil, nil
	}

	userUUID, err := uuid.Parse(user.Id)
	if err != nil {
		return nil, err
	}

	return &models.User{
		Id:           userUUID.String(),
		StudentID:    user.StudentID,
		Email:        user.Email,
		Name:         user.Name,
		PasswordHash: user.PasswordHash,
		Role:         user.Role,
		PhoneNumber:  user.PhoneNumber,
		Year:         user.Year,
		DepartmentID: user.DepartmentID,
	}, nil
}
