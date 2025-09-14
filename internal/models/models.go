package models

import "github.com/google/uuid"

type Cat struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	YearsExperience int       `json:"years_experience"`
	Breed           string    `json:"breed"`
	Salary          float32   `json:"salary"`
}

func NewCat(name string, yearsExperience int, breed string, salary float32) *Cat {
	return &Cat{
		ID:              uuid.New(),
		Name:            name,
		YearsExperience: yearsExperience,
		Breed:           breed,
		Salary:          salary,
	}
}
