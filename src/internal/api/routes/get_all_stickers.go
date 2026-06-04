package routes

import (
	"encoding/json"
	"net/http"
	"stickers-service/internal/pipeline/get_all_stickers"
	"stickers-service/internal/shared"
)

type GetAllStickersRoute struct {
	GetAllStickersPipeline *get_all_stickers.GetAllStickersPipeline
}

func NewGetAllStickersRoute(getAllStickersPipeline *get_all_stickers.GetAllStickersPipeline) *GetAllStickersRoute {
	return &GetAllStickersRoute{
		GetAllStickersPipeline: getAllStickersPipeline,
	}
}

func (h *GetAllStickersRoute) GetAllStickers(w http.ResponseWriter, r *http.Request) {
	
	result, err := h.GetAllStickersPipeline.Run()
	if err.Message != "" { 
		shared.WriteErrorHTTP(w, err.ErrorCode, err.Message)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(result)
}