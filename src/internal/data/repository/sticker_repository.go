package repository

import (
	"errors"
	"net/http"

	"gorm.io/gorm"
	"stickers-service/internal/api/schemas"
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
	result := r.db.Find(&stickers)
	if result.Error != nil {
		return []models.Sticker{}, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	return stickers, shared.ErrorResponse{}
}

func (r *StickerRepository) GetStickerById(id uint) (*models.Sticker, shared.ErrorResponse) {
	var sticker models.Sticker
	result := r.db.First(&sticker, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return &models.Sticker{}, shared.NewErrorResponse(http.StatusNotFound, result.Error.Error())
	}

	if result.Error != nil {
		return &models.Sticker{}, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	return &sticker, shared.ErrorResponse{}
}

func (r *StickerRepository) UpdateSticker(entity schemas.UpdatetickerRequest) (models.Sticker, shared.ErrorResponse) {
	var sticker models.Sticker
	result := r.db.First(&sticker, entity.ID)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Sticker{}, shared.NewErrorResponse(http.StatusNotFound, result.Error.Error())
	}

	if result.Error != nil {
		return models.Sticker{}, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	sticker.Number = entity.Number
	sticker.Type = entity.Type
	sticker.Position = entity.Position

	result = r.db.Save(&sticker)
	if result.Error != nil {
		return models.Sticker{}, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	return sticker, shared.ErrorResponse{}
}

func (r *StickerRepository) DeleteSticker(id uint) (uint, shared.ErrorResponse) {
	result := r.db.Delete(&models.Sticker{}, id)

	if result.RowsAffected == 0 {
		return 0, shared.NewErrorResponse(http.StatusNotFound, "sticker not found")
	}

	if result.Error != nil {
		return 0, shared.NewErrorResponse(http.StatusInternalServerError, result.Error.Error())
	}

	return id, shared.ErrorResponse{}
}
