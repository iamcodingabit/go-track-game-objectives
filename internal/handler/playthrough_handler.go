package handler

import "iamcodingabit/go-track-game-objectives/internal/store"

type PlaythroughHandler struct{
	store *store.PlaythroughStore
}

func NewPlaythroughHandler(s *store.Store) *PlaythroughHandler{
	return &PlaythroughHandler{
		store: s.Playthrough,
	}
}