package update_sticker

import (
	"net/http"
	"strconv"

	"stickers-service/internal/api/schemas"
	"stickers-service/internal/data/interfaces"
	"stickers-service/internal/shared"
)

type UpdateStickerPipeline struct {
	repository interfaces.StickerInterface
}

func NewUpdateStickerPipeline(repo interfaces.StickerInterface) UpdateStickerPipeline {
	return UpdateStickerPipeline{repository: repo}
}

func (p *UpdateStickerPipeline) Run(id string, req schemas.UpdatetickerRequest) (schemas.UpdateStickerResponse, shared.ErrorResponse) {
	val64, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return schemas.UpdateStickerResponse{}, shared.NewErrorResponse(http.StatusBadRequest, "Invalid Request Route")
	}

	req.ID = uint(val64)

	result, errResp := p.repository.UpdateSticker(req)
	if errResp.Message != "" {
		return schemas.UpdateStickerResponse{}, shared.NewErrorResponse(errResp.ErrorCode, errResp.Message)
	}

	return schemas.UpdateStickerResponse{
		ID:        result.ID,
		Number:    result.Number,
		Type:      result.Type,
		Position:  result.Position,
		UpdatedAt: result.UpdatedAt,
	}, shared.ErrorResponse{}
}
