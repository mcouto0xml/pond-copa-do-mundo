package interfaces

import (
	"stickers-service/internal/data/models"
	"stickers-service/internal/api/schemas"
)


type StickerInterface interface{
	CreateSticker(schemas.CreateStickerRequest) (models.Sticker, error)
	GetStickerById(id uint) (models.Sticker, error)
	GetAllStickers() ([]models.Sticker, error)
	UpdateSticker() (models.Sticker, error)
	DeleteSticker() (uint, error)
}