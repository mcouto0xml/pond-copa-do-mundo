package schemas

import(
	"stickers-service/internal/data/models"
)

type CreateStickerRequest struct{
	Number 		string 				`json:"number"`
	Type		models.Type      	`json:"type"`
	Position	models.Position 	`json:"position"`
}