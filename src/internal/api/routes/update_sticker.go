package routes

import (
	"encoding/json"
	"net/http"

	"fmt"

	"github.com/gorilla/mux"
	"stickers-service/internal/api/schemas"
	"stickers-service/internal/pipeline/update_sticker"
	"stickers-service/internal/shared"
)

type UpdateStickerRoute struct {
	UpdateStickerPipeline update_sticker.UpdateStickerPipeline
}

func NewUpdateStickerRoute(updateStickerPipeline update_sticker.UpdateStickerPipeline) UpdateStickerRoute {
	return UpdateStickerRoute{UpdateStickerPipeline: updateStickerPipeline}
}

func (h *UpdateStickerRoute) UpdateSticker(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var request schemas.UpdatetickerRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		shared.WriteErrorHTTP(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	result, err := h.UpdateStickerPipeline.Run(id, request)
	if err.Message != "" {
		shared.WriteErrorHTTP(w, err.ErrorCode, err.Message)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
