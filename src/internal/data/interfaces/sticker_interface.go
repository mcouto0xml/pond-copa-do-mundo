package interfaces

import (
	"stickers-service/internal/data/models"
	"stickers-service/internal/api/schemas"
	"stickers-service/internal/shared"
)


type StickerInterface interface{
	CreateSticker(entity *models.Sticker) (*models.Sticker, shared.ErrorResponse)
	GetStickerById(id uint) (*models.Sticker, shared.ErrorResponse)
	GetAllStickers() ([]models.Sticker, shared.ErrorResponse)
	UpdateSticker(entity schemas.UpdatetickerRequest) (models.Sticker, shared.ErrorResponse)
	DeleteSticker(id uint) (uint, shared.ErrorResponse)
}