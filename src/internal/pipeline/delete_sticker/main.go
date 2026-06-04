package delete_sticker

import (
	"net/http"
	"strconv"

	"stickers-service/internal/api/schemas"
	"stickers-service/internal/data/interfaces"
	"stickers-service/internal/shared"
)

type DeleteStickerPipeline struct {
	repository interfaces.StickerInterface
}

func NewDeleteStickerPipeline(repo interfaces.StickerInterface) DeleteStickerPipeline {
	return DeleteStickerPipeline{repository: repo}
}

func (p *DeleteStickerPipeline) Run(id string) (schemas.DeleteStickerResponse, shared.ErrorResponse) {
	val64, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return schemas.DeleteStickerResponse{}, shared.NewErrorResponse(http.StatusBadRequest, "Invalid Request Route")
	}

	deletedID, errResp := p.repository.DeleteSticker(uint(val64))
	if errResp.Message != "" {
		return schemas.DeleteStickerResponse{}, shared.NewErrorResponse(errResp.ErrorCode, errResp.Message)
	}

	return schemas.DeleteStickerResponse{ID: deletedID}, shared.ErrorResponse{}
}
