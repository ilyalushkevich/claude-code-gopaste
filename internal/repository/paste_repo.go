package repository

import (
	"gopaste/internal/models"

	"gorm.io/gorm"
)

type PasteRepository interface {
	Create(p *models.Paste) error
	FindBySlug(slug string) (*models.Paste, error)
	IncrementViews(slug string, delta int) error
	DeleteBySlug(slug string) error
	DeleteExpired() (int64, error)
}

type pasteRepo struct {
	db *gorm.DB
}

func NewPasteRepository(db *gorm.DB) PasteRepository {
	return &pasteRepo{db: db}
}

func (r *pasteRepo) Create(p *models.Paste) error {
	return r.db.Create(p).Error
}

func (r *pasteRepo) FindBySlug(slug string) (*models.Paste, error) {
	var p models.Paste
	if err := r.db.Where("slug = ?", slug).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *pasteRepo) IncrementViews(slug string, delta int) error {
	return r.db.Model(&models.Paste{}).
		Where("slug = ?", slug).
		UpdateColumn("views", gorm.Expr("views + ?", delta)).
		Error
}

func (r *pasteRepo) DeleteBySlug(slug string) error {
	return r.db.Where("slug = ?", slug).Delete(&models.Paste{}).Error
}

func (r *pasteRepo) DeleteExpired() (int64, error) {
	result := r.db.
		Where("expires_at IS NOT NULL AND expires_at < NOW()").
		Delete(&models.Paste{})
	return result.RowsAffected, result.Error
}
