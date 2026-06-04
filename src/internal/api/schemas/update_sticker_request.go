package schemas

import "stickers-service/internal/data/models"

type UpdatetickerRequest struct {
	ID       uint            `json:"id"`
	Number   string          `json:"number"`
	Type     models.Type     `json:"type"`
	Position models.Position `json:"position"`
}
