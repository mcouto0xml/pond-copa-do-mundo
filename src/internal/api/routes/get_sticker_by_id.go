package routes

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"stickers-service/internal/pipeline/get_sticker_by_id"
	"stickers-service/internal/shared"
)

type GetStickerByIdRoute struct {
	GetStickerByIdPipeline 	get_sticker_by_id.GetStickerByIdPipeline
}

func NewGetStickerByIdRoute(getStickerByIdPipeline get_sticker_by_id.GetStickerByIdPipeline) GetStickerByIdRoute {
	return GetStickerByIdRoute{
		GetStickerByIdPipeline: getStickerByIdPipeline,
	}
}

func (h *GetStickerByIdRoute) GetStickerById(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	result, err := h.GetStickerByIdPipeline.Run(id)
	if err.Message != "" {
		shared.WriteErrorHTTP(w, err.ErrorCode, err.Message)
		return
	}

	json.NewEncoder(w).Encode(result)
}