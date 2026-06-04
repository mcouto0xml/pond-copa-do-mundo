package repository

import (
	"net/http"
	"errors"
	"gorm.io/gorm"
	"stickers-service/internal/data/models"
	"stickers-service/internal/shared"
)

type StickerRepository struct {
	db *gorm.DB
}

func NewStickerRepository(db *gorm.DB) StickerRepository {
	return StickerRepository{db: db}
}

func (r *StickerRepository) CreateSticker(entity *models.Sticker) (*models.Sticker, shared.ErrorResponse) {
	result := r.db.Create(entity)
	if result.Error != nil {
		return &models.Sticker{}, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	return entity, shared.ErrorResponse{}
}

func (r *StickerRepository) GetAllStickers() ([]models.Sticker, shared.ErrorResponse) {
	var stickers []models.Sticker
	result := r.db.Preload("Items").Find(&stickers)
	if result.Error != nil {
		return []models.Sticker{}, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	return stickers, shared.ErrorResponse{}
}

func (r *StickerRepository) GetStickerById(id uint) (*models.Sticker, shared.ErrorResponse) {
	var sticker models.Sticker
	result := r.db.Preload("Items").First(&sticker, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return &models.Sticker{}, shared.NewErrorResponse(http.StatusNotFound, result.Error.Error())
	}

	if result.Error != nil {
		return &models.Sticker{}, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	return &sticker, shared.ErrorResponse{}
}
