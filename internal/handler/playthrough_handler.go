package handler

import (
	"context"
	"iamcodingabit/go-track-game-objectives/internal/store"
	"net/http"
)

type playthroughStore interface{
	List(ctx context.Context) ([]store.Playthrough, error)
	GetObjectivesByPlaythroughId(id int64, ctx context.Context) (store.PlaythroughComplete, error)
}

type PlaythroughHandler struct{
	store playthroughStore
}

func NewPlaythroughHandler(s playthroughStore) *PlaythroughHandler{
	return &PlaythroughHandler{
		store: s,
	}
}

func (ph *PlaythroughHandler) GetAllPlaythroughHandler(w http.ResponseWriter, r *http.Request){
	playthroughs, err := ph.store.List(r.Context())
	if err != nil{
		http.Error(w, "Fail to retrieve playthrough", http.StatusInternalServerError)
		return
	}

	writeResponse(w, playthroughs)
}

func (ph *PlaythroughHandler) GetPlaythroughObjectivesHandler(w http.ResponseWriter, r *http.Request){
	id, err := getIdFromPath(r)
	if err!=nil{
		http.Error(w, "first thing first", http.StatusInternalServerError)
		return
	}

	playthroughObjectives, err := ph.store.GetObjectivesByPlaythroughId(id, r.Context())
	if err!=nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeResponse(w, playthroughObjectives)
}