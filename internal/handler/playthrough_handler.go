package handler

import (
	"iamcodingabit/go-track-game-objectives/internal/store"
	"net/http"
)

type PlaythroughHandler struct{
	store *store.PlaythroughStore
}

func NewPlaythroughHandler(s *store.Store) *PlaythroughHandler{
	return &PlaythroughHandler{
		store: s.Playthrough,
	}
}

func (ph *PlaythroughHandler) GetAllPlaythroughHandler(w http.ResponseWriter, r *http.Request){
	playthroughs, err := ph.store.List(r.Context())
	if (err != nil){
		http.Error(w, "Fail to retrieve game", http.StatusInternalServerError)
		return
	}

	writeResponse(w, playthroughs)
}