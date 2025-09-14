package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/ocuprum/spy-cat-agency/internal/models"
)

type CatsRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.Cat, error)
	Paginate(ctx context.Context, limit, offset int) ([]models.Cat, error)
	Create(ctx context.Context, cat *models.Cat) error
	UpdateSalary(ctx context.Context, id uuid.UUID, salary float32) error
	Delete(ctx context.Context, ids []uuid.UUID) error
}
