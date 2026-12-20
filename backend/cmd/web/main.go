package main

import (
	
	"iamcodingabit/go-track-game-objectives/internal/handler"
	"iamcodingabit/go-track-game-objectives/internal/store"
	
	"log"
	"net/http"
)


func main(){
	db, err := store.OpenDB("journal.db")
	if(err != nil){
		log.Fatal(err)
	}
	defer db.Close()
	
	store, err := store.NewStore(db)
	store.MakeMigrations()

	h, err := handler.NewHandler(store)

	router := http.NewServeMux();
	router.HandleFunc("GET /api/games", h.Game.GetAllGamesHandler)
	router.HandleFunc("GET /api/game/{id}", h.Game.GetGameByIdHandler)
	router.HandleFunc("DELETE /api/game/{id}", h.Game.DeleteGameHandler)
	router.HandleFunc("POST /api/game", h.Game.AddGameHandler)
	router.HandleFunc("PATCH /api/game/{id}", h.Game.UpdateGameFieldHandler)

	router.HandleFunc("GET /api/platforms", h.Platform.GetAllPlatformHandler)
	router.HandleFunc("POST /api/platform", h.Platform.AddNewPlatformHandler)
	router.HandleFunc("DELETE /api/platform/{id}", h.Platform.DeletePlatformHandler) //DELETE PLATFORM DETAIL
	router.HandleFunc("PATCH /api/platform/{id}", h.Platform.UpdatePlatformHandler)//UPDATE PLATFORM DETAIL

	router.HandleFunc("GET /api/playthroughs", h.Playthrough.GetAllPlaythroughHandler)//GET ALL PLAYTHROUGHS
	router.HandleFunc("GET /api/game/{id}/playthroughs", h.Playthrough.GetPlaythroughtsByIdHandler)
	router.HandleFunc("GET /api/playthrough/{id}", h.Playthrough.GetPlaythroughObjectivesHandler)
	router.HandleFunc("PATCH /api/playthrough/{id}/status", h.Playthrough.UpdateObjectiveHandler)
	router.HandleFunc("POST /api/playthrough/", h.Playthrough.AddPlaythroughHandler)
	router.HandleFunc("POST /api/playthrough/{id}/objective", h.Playthrough.AddObjectiveHandler)
	
	//GET ONE PLAYTHROUGH WITH OBJECTIVES


	http.ListenAndServe(":8080", router)
}