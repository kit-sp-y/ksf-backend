package services

import (
    "context"
    "errors"
    "time"

    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
    "golang.org/x/crypto/bcrypt"
)

type AuthService struct {
    Repo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
    return &AuthService{Repo: repo}
}

func (s *AuthService) Register(ctx context.Context, in *requests.RegisterRequest) error {
    existEmail, err := s.Repo.FindByEmail(ctx, in.Email)
    if err != nil {
        return err
    }
    if existEmail != nil {
        return errors.New("email already exists")
    }

    existStudentID, err := s.Repo.FindByStudentID(ctx, in.StudentID)
    if err != nil {
        return err
    }
    if existStudentID != nil {
        return errors.New("student ID already exists")
    }

    existPhoneNumber, err := s.Repo.FindByPhoneNumber(ctx, in.PhoneNumber)
    if err != nil {
        return err
    }
    if existPhoneNumber != nil {
        return errors.New("phone number already exists")
    }

    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(in.PasswordHash), bcrypt.DefaultCost)
    if err != nil {
        return errors.New("failed to hash password")
    }

    user := &models.User{
		Id: 		  utils.GenerateUUID(),
        StudentID:    in.StudentID,
        CreatedAt:    time.Now(),
        Email:        in.Email,
        Name:         in.Name,
        PasswordHash: string(hashedPassword),
        Role:         "member",
        PhoneNumber:  in.PhoneNumber,
        Year:         in.Year,
        DepartmentID: in.DepartmentID,
    }

    err = s.Repo.Create(ctx, user)
    if err != nil {
        return errors.New("failed to create user: " + err.Error())
    }
    return nil
}

func (s *AuthService) Login(email, password string) (*responses.LoginResponse, error) {
    user, err := s.Repo.GetUserByEmail(email)
    if err != nil {
        return nil, errors.New("invalid email or password")
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
        return nil, errors.New("invalid email or password")
    }

    accessToken, err := utils.GenerateAccessToken(user.Id, string(user.Role))
    if err != nil {
        return nil, errors.New("failed to generate token")
    }

    refreshToken, err := utils.GenerateRefreshToken(user.Id)
    if err != nil {
        return nil, errors.New("failed to generate refresh token")
    }

    return &responses.LoginResponse{
        Status:       "success",
        Message:      "login successful",
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
    }, nil
}

func (s *AuthService) GetUserByID(userID string) (*models.User, error) {
    return s.Repo.GetUserByID(userID)
}