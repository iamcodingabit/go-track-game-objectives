package handler

import (
	"context"
	"encoding/json"
	"iamcodingabit/go-track-game-objectives/internal/store"
	"net/http"
)

type playthroughStore interface{
	List(ctx context.Context) ([]store.Playthrough, error)
	GetObjectivesByPlaythroughId(id int64, ctx context.Context) (store.PlaythroughComplete, error)
	UpdateObjectiveStatus(ctx context.Context, objective_id int64) (store.UpdatedPlaythrough, error)
	AddPlaythrough(ctx context.Context, name, description string, game_id, platform_id int64) (store.Playthrough, error)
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

type PlaythroughResponse struct{
	ID int64 `json:"id,omitempty"`
	Name string `json:"name"`
	Description string `json:"description,omitempty"`
	Status string `json:"status,omitempty"`
	Game_ID int64 `json:"game_id"`
	Platform_ID int64 `json:"platform_id"`
}

func(ph *PlaythroughHandler) AddPlaythroughHandler (w http.ResponseWriter, r *http.Request){
	//Get body info
	var body PlaythroughResponse

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, "Fail to add new playthrough", http.StatusInternalServerError)
		return
	}

	res, err := ph.store.AddPlaythrough(r.Context(), body.Name, body.Description, body.Game_ID, body.Platform_ID)
	if err != nil {
		http.Error(w, "Fail to add new playthrough", http.StatusInternalServerError)
		return
	}

	body.ID = res.ID
	body.Name = res.Name
	body.Description = res.Description
	body.Status = res.Status
	body.Game_ID = res.GameID
	body.Platform_ID = res.PlatformID

	writeResponse(w, body)
}

func (ph *PlaythroughHandler) GetPlaythroughObjectivesHandler(w http.ResponseWriter, r *http.Request){
	id, err := getIdFromPath(r)
	if err!=nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	playthroughObjectives, err := ph.store.GetObjectivesByPlaythroughId(id, r.Context())
	if err!=nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeResponse(w, playthroughObjectives)
}

func (ph *PlaythroughHandler) UpdateObjectiveHandler(w http.ResponseWriter, r *http.Request){
	objective_id, err := getIdFromPath(r)
	if err!= nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	updatedPlaythroughObjective, err := ph.store.UpdateObjectiveStatus(r.Context(), objective_id)
	writeResponse(w, updatedPlaythroughObjective)
}