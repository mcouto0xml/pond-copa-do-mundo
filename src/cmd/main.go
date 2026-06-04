package main

import (
	"log"
	"net/http"

	"stickers-service/internal/api/routes"
	"stickers-service/internal/core"
	"stickers-service/internal/data/models"
	"stickers-service/internal/data/repository"
	"stickers-service/internal/pipeline/create_sticker"
	"stickers-service/internal/pipeline/delete_sticker"
	"stickers-service/internal/pipeline/get_all_stickers"
	"stickers-service/internal/pipeline/get_sticker_by_id"
	"stickers-service/internal/pipeline/update_sticker"

	"github.com/gorilla/mux"
)

func main() {
	cfg := core.LoadConfig()
	db := core.NewDBConnection(cfg)

	db.AutoMigrate(&models.Sticker{})

	repo := repository.NewStickerRepository(db)

	createPipeline := create_sticker.NewCreateStickerPipeline(&repo)
	getAllPipeline := get_all_stickers.NewGetAllStickersPipeline(&repo)
	getByIdPipeline := get_sticker_by_id.NewGetStickerByIdPipeline(&repo)
	updatePipeline := update_sticker.NewUpdateStickerPipeline(&repo)
	deletePipeline := delete_sticker.NewDeleteStickerPipeline(&repo)

	createRoute := routes.NewCreateStickerRoute(&createPipeline)
	getAllRoute := routes.NewGetAllStickersRoute(&getAllPipeline)
	getByIdRoute := routes.NewGetStickerByIdRoute(getByIdPipeline)
	updateRoute := routes.NewUpdateStickerRoute(updatePipeline)
	deleteRoute := routes.NewDeleteStickerRoute(deletePipeline)

	r := mux.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			log.Printf("%s %s", req.Method, req.URL.Path)
			next.ServeHTTP(w, req)
		})
	})

	r.HandleFunc("/stickers", createRoute.CreateSticker).Methods(http.MethodPost)
	r.HandleFunc("/stickers", getAllRoute.GetAllStickers).Methods(http.MethodGet)
	r.HandleFunc("/stickers/{id}", getByIdRoute.GetStickerById).Methods(http.MethodGet)
	r.HandleFunc("/stickers/{id}", updateRoute.UpdateSticker).Methods(http.MethodPut)
	r.HandleFunc("/stickers/{id}", deleteRoute.DeleteSticker).Methods(http.MethodDelete)

	addr := ":" + cfg.Port
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
