package schemas

import (
	"stickers-service/internal/data/models"
)

type GetAllStickersResponse struct{
	Entities 	[]models.Sticker
}