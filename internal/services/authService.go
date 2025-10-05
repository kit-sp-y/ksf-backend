package services

import (
	"context"
	"errors"
	"fmt"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services/mappers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type AuthService struct {
	Repo                *repository.UserRepository
	TokenBlacklistRepo  *repository.TokenBlacklistRepository
	NotificationService *NotificationService
}

func NewAuthService(repo *repository.UserRepository, tokenBlacklistRepo *repository.TokenBlacklistRepository, notificationService *NotificationService) *AuthService {
	return &AuthService{
		Repo:                repo,
		TokenBlacklistRepo:  tokenBlacklistRepo,
		NotificationService: notificationService,
	}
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

	// Handle DepartmentID - set to nil if empty string
	var departmentID *string
	if in.DepartmentID != nil && *in.DepartmentID != "" {
		departmentID = in.DepartmentID
	}

	user := &models.User{
		Id:           utils.GenerateUUID(),
		StudentID:    in.StudentID,
		CreatedAt:    time.Now(),
		Email:        in.Email,
		Name:         in.Name,
		PasswordHash: string(hashedPassword),
		Role:         "member",
		PhoneNumber:  in.PhoneNumber,
		Year:         in.Year,
		DepartmentID: departmentID,
	}

	err = s.Repo.Create(ctx, user)
	if err != nil {
		return errors.New("failed to create user: " + err.Error())
	}

	notiReq := requests.CreateNotificationRequest{
		Message: "ท่านได้สมัครสมาชิกได้สำเร็จ ขั้นตอนต่อไปท่านสามารถสมัครร้านค้าได้เลยโดยที่ต้องใช้คีย์ที่ทางเรามอบให้หรือหากต้องการเข้าร่วมร้านค้า ท่านสามารถให้เพื่อนที่เป็นผู้จัดการร้านเชิญท่านได้เลย",
		Title:   "ยินดีต้อนรับสู่ระบบเกษตรแฟร์",
		UserId:  &user.Id,
	}
	_, _ = s.NotificationService.CreateNotification(notiReq)

	return nil
}
func (s *AuthService) Login(email, password string) (*responses.LoginResponse, string, error) {
	user, err := s.Repo.GetUserByEmail(email)
	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	accessToken, err := utils.GenerateAccessToken(user.Id, string(user.Role))
	if err != nil {
		return nil, "", errors.New("failed to generate token")
	}

	refreshToken, err := utils.GenerateRefreshToken(user.Id)
	if err != nil {
		return nil, "", errors.New("failed to generate refresh token")
	}
	fmt.Print("user = ", user)
	// ใช้ mappers เพื่อคืนข้อมูล user
	userResp := mappers.ToUserResponse(user)

	loginResponse := &responses.LoginResponse{
		Status:      "success",
		Message:     "login successful",
		AccessToken: accessToken,
		User:        userResp,
	}

	return loginResponse, refreshToken, nil
}

func (s *AuthService) GetUserByID(userID string) (*models.User, error) {
	return s.Repo.GetUserByID(userID)
}

// ValidateToken checks if a token is valid and not blacklisted
func (s *AuthService) ValidateToken(ctx context.Context, tokenID string) error {
	if s.TokenBlacklistRepo == nil {
		return nil // ถ้าไม่มี blacklist repository ให้ผ่าน
	}

	isBlacklisted, err := s.TokenBlacklistRepo.IsTokenBlacklisted(ctx, tokenID)
	if err != nil {
		return errors.New("failed to check token blacklist")
	}
	if isBlacklisted {
		return errors.New("token has been revoked")
	}
	return nil
}

// RefreshTokenWithRotation generates new access and refresh tokens while blacklisting the old refresh token
func (s *AuthService) RefreshTokenWithRotation(ctx context.Context, oldRefreshToken string) (*responses.LoginResponse, string, error) {
	claims, err := utils.ParseRefresh(oldRefreshToken)
	if err != nil {
		return nil, "", errors.New("invalid refresh token")
	}

	// Check if token is blacklisted
	if err := s.ValidateToken(ctx, claims.TokenID); err != nil {
		return nil, "", err
	}

	user, err := s.GetUserByID(claims.ID)
	if err != nil {
		return nil, "", errors.New("user not found")
	}

	// Blacklist the old refresh token
	if s.TokenBlacklistRepo != nil {
		err = s.TokenBlacklistRepo.BlacklistToken(ctx, claims.TokenID, claims.ID, "refresh", claims.ExpiresAt.Time)
		if err != nil {
			return nil, "", errors.New("failed to invalidate old token")
		}
	}

	// Generate new tokens
	newAccessToken, err := utils.GenerateAccessToken(user.Id, string(user.Role))
	if err != nil {
		return nil, "", errors.New("failed to generate new access token")
	}

	newRefreshToken, err := utils.GenerateRefreshToken(user.Id)
	if err != nil {
		return nil, "", errors.New("failed to generate new refresh token")
	}

	// คืนข้อมูล user ด้วย
	userResp := mappers.ToUserResponse(user)

	response := &responses.LoginResponse{
		Status:      "success",
		Message:     "token refreshed successfully",
		AccessToken: newAccessToken,
		User:        userResp,
	}

	return response, newRefreshToken, nil
}

// Logout blacklists the refresh token
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil // No token to blacklist
	}

	claims, err := utils.ParseRefresh(refreshToken)
	if err != nil {
		return nil // Invalid token, consider it already logged out
	}

	// Blacklist the refresh token
	if s.TokenBlacklistRepo != nil {
		return s.TokenBlacklistRepo.BlacklistToken(ctx, claims.TokenID, claims.ID, "refresh", claims.ExpiresAt.Time)
	}

	return nil
}
