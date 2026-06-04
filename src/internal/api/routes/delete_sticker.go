package routes

import (
	"net/http"

	"github.com/gorilla/mux"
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
	id := mux.Vars(r)["id"]

	_, err := h.DeleteStickerPipeline.Run(id)
	if err.Message != "" {
		shared.WriteErrorHTTP(w, err.ErrorCode, err.Message)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
