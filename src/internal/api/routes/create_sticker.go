package routes

import (
	"encoding/json"
	"net/http"
	"stickers-service/internal/api/schemas"
	"stickers-service/internal/pipeline/create_sticker"
	"stickers-service/internal/shared"
	"fmt"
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
		shared.WriteErrorHTTP(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	result, err := h.CreateStickerPipeline.Run(request)
	if err.Message != "" { 
		shared.WriteErrorHTTP(w, err.ErrorCode, err.Message)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(result)

}