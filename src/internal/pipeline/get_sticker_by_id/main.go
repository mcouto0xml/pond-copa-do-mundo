package get_sticker_by_id

import (
	"net/http"
	"stickers-service/internal/api/schemas"
	"stickers-service/internal/data/interfaces"
	"stickers-service/internal/shared"
	"strconv"
)


type GetStickerByIdPipeline struct{
	repository 	 interfaces.StickerInterface
}

func NewGetStickerByIdPipeline(repo interfaces.StickerInterface) GetStickerByIdPipeline{
	return GetStickerByIdPipeline{
		repository: repo,
	}
}

func (p *GetStickerByIdPipeline) Run(id string) (schemas.GetStickerByIdResponse, shared.ErrorResponse) {
	val64, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return schemas.GetStickerByIdResponse{}, shared.NewErrorResponse(http.StatusBadRequest, "Invalid Request Route")
	}

	id_uint := uint(val64)

	result, error := p.repository.GetStickerById(id_uint)
	if error.Message != "" {
		return schemas.GetStickerByIdResponse{}, shared.NewErrorResponse(error.ErrorCode, error.Message)
	}

	return schemas.GetStickerByIdResponse{
		ID: result.ID,
		Number: result.Number,
		Type: result.Type,
		Position: result.Position,
		CreatedAt: result.CreatedAt,
	}, shared.ErrorResponse{}
}