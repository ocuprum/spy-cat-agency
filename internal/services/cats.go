package services

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/ocuprum/spy-cat-agency/internal/models"
	"github.com/ocuprum/spy-cat-agency/internal/repositories"
)

type CatsService struct {
	log *slog.Logger
	rep repositories.CatsRepository
}

func NewCatsService(log *slog.Logger, rep repositories.CatsRepository) *CatsService {
	return &CatsService{
		log: log.With(slog.String("component", "cats-service")),
		rep: rep,
	}
}

func (s *CatsService) Get(ctx context.Context, id uuid.UUID) (*models.Cat, error) {
	return s.rep.GetByID(ctx, id)
}

func (s *CatsService) Paginate(ctx context.Context, limit, offset int) ([]models.Cat, error) {
	return s.rep.Paginate(ctx, limit, offset)
}

func (s *CatsService) Create(ctx context.Context, name string, yearsExperience int, breed string, salary float32) (*models.Cat, error) {
	cat := models.NewCat(name, yearsExperience, breed, salary)

	return cat, s.rep.Create(ctx, cat)
}

func (s *CatsService) UpdateSalary(ctx context.Context, id uuid.UUID, salary float32) error {
	return s.rep.UpdateSalary(ctx, id, salary)
}

func (s *CatsService) Remove(ctx context.Context, ids []uuid.UUID) error {
	return s.rep.Delete(ctx, ids)
}
