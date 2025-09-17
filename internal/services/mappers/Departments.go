package mappers

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

func MapDepartmentsToResponse(departments []models.Department) []responses.DepartmentResponse {
    result := make([]responses.DepartmentResponse, 0, len(departments))
    for _, d := range departments {
        result = append(result, responses.DepartmentResponse{
            Id:             d.Id,
            Name:           d.Name,
            DepartmentCode: d.DepartmentCode,
        })
    }
    return result
}