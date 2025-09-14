package models

import "github.com/google/uuid"

type GetCatsParams struct {
	Limit  int `query:"limit" validate:"gte=-1"`
	Offset int `query:"offset" validate:"gte=0"`
}

type CreateCatRequest struct {
	Name            string  `json:"name"`
	YearsExperience int     `json:"years_experience"`
	Breed           string  `json:"breed"`
	Salary          float32 `json:"salary"`
}

type UpdateCatsSalaryRequest struct {
	Salary float32 `json:"salary"`
}

type RemoveCatsRequest struct {
	IDs []uuid.UUID `json:"ids"`
}
