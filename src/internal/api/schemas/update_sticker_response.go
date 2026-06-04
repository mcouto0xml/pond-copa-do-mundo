package schemas

import (
	"stickers-service/internal/data/models"
	"time"
)

type UpdateStickerResponse struct {
	ID        uint            `json:"id"`
	Number    string          `json:"number"`
	Type      models.Type     `json:"type"`
	Position  models.Position `json:"position"`
	UpdatedAt time.Time       `json:"updated_at"`
}
