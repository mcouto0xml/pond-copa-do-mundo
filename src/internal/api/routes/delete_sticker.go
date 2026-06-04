package routes

import (
	"encoding/json"
	"net/http"

	"stickers-service/internal/pipeline/delete_sticker"
	"stickers-service/internal/shared"
)

type DeleteStickerRoute struct {
	DeleteStickerPipeline delete_sticker.DeleteStickerPipeline
}

func NewDeleteStickerRoute(deleteStickerPipeline delete_sticker.DeleteStickerPipeline) DeleteStickerRoute {
	return DeleteStickerRoute{DeleteStickerPipeline: deleteStickerPipeline}
}

func (h *DeleteStickerRoute) DeleteSticker(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	result, err := h.DeleteStickerPipeline.Run(id)
	if err.Message != "" {
		shared.WriteErrorHTTP(w, err.ErrorCode, err.Message)
		return
	}

	json.NewEncoder(w).Encode(result)
}
