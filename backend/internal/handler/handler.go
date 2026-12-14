package handler

import (
	"iamcodingabit/go-track-game-objectives/internal/store"
	"net/http"
	"strconv"
)

type Handler struct {
	Game *GameHandler
	Platform *PlatformHandler
	Playthrough *PlaythroughHandler
}

func NewHandler(s *store.Store) (*Handler, error) {
	return &Handler{
		Game: &GameHandler{store: s.Games},
		Platform: &PlatformHandler{store: s.Platform},
		Playthrough: &PlaythroughHandler{store: s.Playthrough},
	}, nil
}

func getIdFromPath(r *http.Request)(int64, error){
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err!=nil {
		return 0, err
	}

	return id, nil
}