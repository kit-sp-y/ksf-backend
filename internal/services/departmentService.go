package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type DepartmentService struct {
	Repo          *repository.DepartmentRepository
	FacultiesRepo *repository.FacultiesRepository
}

func NewDepartmentService(repo *repository.DepartmentRepository, facultiesRepo *repository.FacultiesRepository) *DepartmentService {
	return &DepartmentService{Repo: repo, FacultiesRepo: facultiesRepo}
}

func (s *DepartmentService) GetDepartmentsByFacultiesId(facultyId string) ([]responses.DepartmentResponse, error) {
	departments, err := s.Repo.GetDepartmentsByFacultiesId(facultyId)
	if err != nil {
		return nil, err
	}
	var resp []responses.DepartmentResponse
	for _, d := range departments {
		resp = append(resp, responses.DepartmentResponse{
			Id:             d.Id,
			Name:           d.Name,
			DepartmentCode: d.DepartmentCode,
		})
	}
	return resp, nil
}

func (s *DepartmentService) CreateDepartment(req requests.CreateDepartmentRequest) (*responses.DepartmentCreateResponse, error) {
	department := &models.Department{
		Name:           req.Name,
		DepartmentCode: req.DepartmentCode,
		FacultiesID:    &req.FacultiesId,
	}
	if err := s.Repo.CreateDepartment(department); err != nil {
		return &responses.DepartmentCreateResponse{Message: err.Error()}, err
	}
	return &responses.DepartmentCreateResponse{Message: "สร้างภาควิชาสำเร็จ"}, nil
}

func (s *DepartmentService) EditDepartment(id string, req requests.EditDepartmentRequest) (*responses.DepartmentEditResponse, error) {
	existingDept, err := s.Repo.FindDepartmentById(id)
	if err != nil {
		return &responses.DepartmentEditResponse{Message: err.Error()}, err
	}
	if existingDept == nil {
		return &responses.DepartmentEditResponse{Message: "department not found"}, nil
	}

	faculty, err := s.FacultiesRepo.GetFacultiesById(req.FacultiesId)
	if err != nil {
		return &responses.DepartmentEditResponse{Message: err.Error()}, err
	}
	if faculty == nil {
		return &responses.DepartmentEditResponse{Message: "faculty not found"}, nil
	}

	// ถ้า departmentCode เปลี่ยน ให้ตรวจสอบซ้ำ
	if req.DepartmentCode != existingDept.DepartmentCode {
		department, err := s.Repo.FindDepartmentByDepartmentCode(req.DepartmentCode)
		if err != nil {
			return &responses.DepartmentEditResponse{Message: err.Error()}, err
		}
		if department != nil && department.Id != id {
			return &responses.DepartmentEditResponse{Message: "department code already exists"}, nil
		}
	}

	// ถ้า name เปลี่ยน ให้ตรวจสอบซ้ำ
	if req.Name != existingDept.Name {
		departmentByName, err := s.Repo.FindDepartmentByName(req.Name)
		if err != nil {
			return &responses.DepartmentEditResponse{Message: err.Error()}, err
		}
		if departmentByName != nil && departmentByName.Id != id {
			return &responses.DepartmentEditResponse{Message: "department name already exists"}, nil
		}
	}

	// อัปเดตข้อมูล
	departmentToUpdate := &models.Department{
		Id:             id,
		Name:           req.Name,
		DepartmentCode: req.DepartmentCode,
		FacultiesID:    &faculty.Id,
	}
	if err := s.Repo.UpdateDepartment(departmentToUpdate); err != nil {
		return &responses.DepartmentEditResponse{Message: err.Error()}, err
	}
	return &responses.DepartmentEditResponse{Message: "แก้ไขภาควิชาสำเร็จ"}, nil
}
