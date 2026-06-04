package get_all_stickers

import (
	"stickers-service/internal/api/schemas"
	"stickers-service/internal/data/interfaces"
	"stickers-service/internal/shared"
)


type GetAllStickersPipeline struct {
	repository interfaces.StickerInterface
}

func NewGetAllStickersPipeline(repo interfaces.StickerInterface) GetAllStickersPipeline {
	return GetAllStickersPipeline{
		repository: repo,
	}
}

func (p *GetAllStickersPipeline) Run() (schemas.GetAllStickersResponse, shared.ErrorResponse) {
	result, err := p.repository.GetAllStickers()
	if err.Message != "" {
		return schemas.GetAllStickersResponse{}, shared.NewErrorResponse(err.ErrorCode, err.Message)
	}

	return schemas.GetAllStickersResponse{
		Entities: result,
	}, shared.ErrorResponse{}
}