package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ocuprum/spy-cat-agency/internal/models"
)

type CatsRepository struct {
	db *gorm.DB
}

func NewCatsRepository(db *gorm.DB) *CatsRepository {
	return &CatsRepository{db: db}
}

func (r *CatsRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Cat, error) {
	var cat models.Cat

	err := r.db.WithContext(ctx).Where("id = ?", id).First(&cat).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}
		
		return nil, err
	}

	return &cat, nil
}

func (r *CatsRepository) Paginate(ctx context.Context, limit, offset int) ([]models.Cat, error) {
	var cats []models.Cat

	err := r.db.WithContext(ctx).
		Model(&models.Cat{}).
		Limit(limit).Offset(offset).
		Scan(&cats).Error
	if err != nil {
		return nil, err
	}

	return cats, nil
}

func (r *CatsRepository) Create(ctx context.Context, cat *models.Cat) error {
	return r.db.WithContext(ctx).Create(&cat).Error
}

func (r *CatsRepository) UpdateSalary(ctx context.Context, id uuid.UUID, salary float32) error {
	return r.db.WithContext(ctx).Model(&models.Cat{}).Where("id = ?", id).Update("salary", salary).Error
}

func (r *CatsRepository) Delete(ctx context.Context, ids []uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id IN (?)", ids).Delete(&models.Cat{}).Error
}
