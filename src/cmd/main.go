package main

import (
	"context"
	"log"
	"stickers_service/internal/core"
	"stickers_service/internal/data/repository"
	"stickers_service/internal/pipeline/create_sticker"
	"stickers_service/internal/pipeline/delete_sticker"
	"stickers_service/internal/pipeline/get_all_stickers"
	"stickers_service/internal/pipeline/get_sticker_by_id"
	"stickers_service/internal/pipeline/update_sticker"
	"stickers_service/internal/api/routes"
	"net/http"
	"github.com/gorilla/mux"
)

func main() {
	cfg := core.LoadConfig()

	ctx := context.Background()

	firebaseUtil, err := core.NewFirebase(ctx, cfg)
	if err != nil {
		log.Fatalf("firebase util init failed: %v", err)
	}

	defer firebaseUtil.FirestoreClient.Close()
	log.Println("firebase auth + firestore ready")

	repo := repository.NewPeopleRepository(firebaseUtil.FirestoreClient)
	createPeoplePipeline := create_people.NewCreatePeoplePipeline(repo)
	createPeopleHandler := routes.NewCreatePeopleHTTP(&createPeoplePipeline)

	getPeoplePipeline := getpeople.NewGetPeoplePipeline(repo)
	getPeopleHandler := routes.NewGetPeopleHTTP(&getPeoplePipeline)

	r := mux.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			log.Printf("%s %s", req.Method, req.URL.Path)
			next.ServeHTTP(w, req)
		})
	})

	r.Handle("/people", http.HandlerFunc(createPeopleHandler.CreatePerson)).Methods(http.MethodPost)

	addr := ":" + cfg.Port
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
