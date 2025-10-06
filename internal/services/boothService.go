// internal/services/boothService.go
package services

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
)

type BoothService struct {
	Repo *repository.BoothRepository
}

func NewBoothService(repo *repository.BoothRepository) *BoothService {
	return &BoothService{Repo: repo}
}


func normalizeBoothName(in string) string {
	s := strings.TrimSpace(in)
	s = strings.TrimPrefix(s, "M-")
	s = strings.TrimPrefix(s, "M")

	if n, err := strconv.Atoi(s); err == nil {
		return fmt.Sprintf("M%02d", n)
	}

	return "M" + s
}


func (s *BoothService) CreateBooth(req requests.CreateBoothRequest) (*models.Booth, error) {
	name := normalizeBoothName(req.Name)

	newBooth := &models.Booth{
		Name: name,
	}

	if err := s.Repo.CreateBooth(newBooth); err != nil {
		return nil, err
	}
	return newBooth, nil
}


func (s *BoothService) CreateBooths(req requests.CreateBoothsRequest) ([]*models.Booth, error) {
	maxNum, err := s.Repo.GetMaxBoothNumber()
	if err != nil {
		return nil, err
	}

	created := make([]*models.Booth, 0, req.Amount)

	for i := 1; i <= req.Amount; i++ {
		boothName := fmt.Sprintf("M%02d", maxNum+i)
		boothName = normalizeBoothName(boothName)

		newBooth := &models.Booth{
			Name: boothName,
		}
		if err := s.Repo.CreateBooth(newBooth); err != nil {
			return nil, err
		}
		created = append(created, newBooth)
	}

	return created, nil
}

func (s *BoothService) GetAllBooths() ([]models.Booth, error) {
	return s.Repo.GetAllBooths()
}

func (s *BoothService) DeleteAllBooths() error {
	return s.Repo.DeleteAllBooths()
}

