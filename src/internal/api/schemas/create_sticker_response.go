package schemas

import(
	"stickers-service/internal/data/models"
	"time"
)


type CreateStickerResponse struct{
	ID			uint				`json:"id"`
	Number 		string 				`json:"number"`
	Type		models.Type      	`json:"type"`
	Position	models.Position 	`json:"position"`
	CreatedAt   time.Time			`json:"created_at"`
}