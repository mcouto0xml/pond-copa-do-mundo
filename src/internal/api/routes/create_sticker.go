package routes

import (
	"stickers-service/internal/shared"
	"encoding/json"
	"net/http"
	"stickers_service/internal/api/schemas"
	"stickers_service/internal/pipeline/create_sticker"
	"stickers_service/internal/shared"
)

type CreateStickerRoute struct {
	CreateStickerPipeline *create_sticker.CreateStickerPipeline
}

func NewCreateStickerRoute(createStickerPipeline *create_sticker.CreateStickerPipeline) *CreateStickerRoute {
	return &CreateStickerRoute{
		CreateStickerPipeline: createStickerPipeline,
	}
}

func (h *CreateStickerRoute) CreateSticker(w http.ResponseWriter, r *http.Request) {
	var request schemas.CreateStickerRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	result, err := h.CreateStickerPipeline.Execute(r.Context(), request)
	if err != nil { 
		shared.WriteErrorHTTP(w, err.)
	}

}