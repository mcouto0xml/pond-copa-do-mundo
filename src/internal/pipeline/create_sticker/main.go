package create_sticker

import (
	"stickers-service/internal/api/schemas"
	"stickers-service/internal/data/interfaces"
	"stickers-service/internal/data/models"
	"stickers-service/internal/shared"
)

type CreateStickerPipeline struct{
	repository interfaces.StickerInterface
}

func NewCreateStickerPipeline(repo interfaces.StickerInterface) CreateStickerPipeline {
	return CreateStickerPipeline{
		repository: repo,
	}
}

func (p CreateStickerPipeline) Run(req schemas.CreateStickerRequest) (schemas.CreateStickerResponse, shared.ErrorResponse) {
	entity := models.Sticker{
		Number: req.Number,
		Type: req.Type,
		Position: req.Position,
	}
	result, err := p.repository.CreateSticker(&entity)
	if err.Message != ""  {
		return schemas.CreateStickerResponse{}, shared.NewErrorResponse(err.ErrorCode, err.Message)
	}

	return schemas.CreateStickerResponse{
		ID: result.ID,
		Number: result.Number,
		Type: result.Type,
		Position: result.Position,
		CreatedAt: result.CreatedAt,
	}, shared.ErrorResponse{}
}