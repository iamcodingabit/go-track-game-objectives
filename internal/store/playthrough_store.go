package store

import (
	"context"
	"database/sql"
)

/*
type Objective struct {
	ID int64 `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	Completed bool `json:"completed"`
	SubObjectives []Objective `json:"subobjectives"`
}

type Playthrough struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	Status string `json:"status"`
	Game Game `json:"game"`
	Platform Platform `json:"platform"`
	Objectives []Objective `json:"objectives"`
}
*/

type Playthrough struct {
	ID          int64
	Name        string
	Description string
	Status      string
	GameID      int64
	PlatformID  int64
}


type PlaythroughStore struct {
	db *sql.DB
}

type PlaythroughDetail struct {
	Game_Name     string
	Platform_Name string
}

type PlaythroughComplete struct {
	Playthrough Playthrough
	Game_Info   PlaythroughDetail
	Objectives []PlaythroughObjective
}

type PlaythroughObjective struct {
 	ID int
	Name string
	Objective_Type string
	Description string
	Priority int
	Is_Completed int64
	Parent_ID any
	Playthrough_ID int
}

func (ps *PlaythroughStore) List(ctx context.Context) ([]Playthrough, error) {
	rows, err := ps.db.QueryContext(ctx, `SELECT id, name, description, status, game_id, platform_id FROM playthrough`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	playthroughs := []Playthrough{}

	for rows.Next() {
		var playthrough Playthrough
		if err := rows.Scan(&playthrough.ID, &playthrough.Name, &playthrough.Description, &playthrough.Status, &playthrough.GameID, &playthrough.PlatformID); err != nil {
			return nil, err
		}
		playthroughs = append(playthroughs, playthrough)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return playthroughs, nil
}

func (ps *PlaythroughStore) AddPlaythrough(ctx context.Context, name, description string, game_id, platform_id int64) (Playthrough, error){
	var newPlaythrough Playthrough
	query := `
		INSERT INTO playthrough (name, description, game_id, platform_id) 
		VALUES($1, $2, $3, $4) RETURNING id, name, description, status, game_id, platform_id;
	`
	rows := ps.db.QueryRowContext(ctx, query, name, description, game_id, platform_id)
	if err := rows.Err(); err != nil {
		return newPlaythrough, err
	}
	rows.Scan(
		&newPlaythrough.ID,
		&newPlaythrough.Name,
		&newPlaythrough.Description,
		&newPlaythrough.Status,
		&newPlaythrough.GameID,
		&newPlaythrough.PlatformID,
	)

	return newPlaythrough, nil
}

func (ps *PlaythroughStore) GetObjectivesByPlaythroughId(id int64, ctx context.Context) (PlaythroughComplete, error) {
	var playthrough Playthrough
	query := `SELECT playthrough.id, 
	playthrough.name, 
	playthrough.description, 
	playthrough.status, 
	playthrough.game_id, 
	playthrough.platform_id 
	FROM playthrough
	WHERE playthrough.id = $1;`

	var detail PlaythroughDetail

	var objectives []PlaythroughObjective

	var playthroughResponse PlaythroughComplete

	rows := ps.db.QueryRowContext(ctx, query, id)
	rows.Scan(&playthrough.ID, 
		&playthrough.Name, 
		&playthrough.Description, 
		&playthrough.Status, 
		&playthrough.GameID, 
		&playthrough.PlatformID)
	playthroughResponse.Playthrough = playthrough

	err := ps.getPlaythroughDetail(&detail, id, ctx)
	if err != nil {
		return playthroughResponse, err
	}
	playthroughResponse.Game_Info = detail
	

	err = ps.getPlaythroughObjectives(&objectives, id, ctx)
	if err != nil {
		return playthroughResponse, err
	}
	playthroughResponse.Objectives  = objectives
	
	return playthroughResponse, nil
}

func (ps *PlaythroughStore) getPlaythroughDetail(detail *PlaythroughDetail, playthrough_id int64, ctx context.Context)(error){
	query := `SELECT game.title, platform.name
	FROM playthrough
	INNER JOIN game ON game.id = playthrough.game_id
	INNER JOIN platform ON platform.id = playthrough.platform_id
	WHERE playthrough.id = $1;`

	rows := ps.db.QueryRowContext(ctx, query, playthrough_id)
	rows.Scan(&detail.Game_Name,
	&detail.Platform_Name)

	return nil
}

func (ps *PlaythroughStore) getPlaythroughObjectives(objectives *[]PlaythroughObjective, playthrough_id int64, ctx context.Context) error {
	query := `SELECT objective.id, 
	objective.name,
	objective.type,
	objective.description,
	objective.priority,
	objective.is_completed,
	objective.parent_id,
	objective.playthrough_id
	FROM objective
	WHERE objective.playthrough_id = $1;`

	rows, err := ps.db.QueryContext(ctx, query, playthrough_id)
	if err  != nil {
		return err
	}

	for rows.Next(){
		var objective PlaythroughObjective
		if err := rows.Scan(
			&objective.ID,
			&objective.Name,
			&objective.Objective_Type,
			&objective.Description,
			&objective.Priority,
			&objective.Is_Completed,
			&objective.Parent_ID,
			&objective.Playthrough_ID,
		); err != nil {
			return err
		}

		*objectives = append(*objectives, objective)
	}

	err = rows.Err(); if err != nil {
		return err
	}

	return nil
}

type UpdatedPlaythrough struct {
	Name string
	Is_Completed int64
}

/*
Using playthrough_id to update objective
*/
func (ps *PlaythroughStore) UpdateObjectiveStatus(ctx context.Context, objective_id int64) (UpdatedPlaythrough, error){
	var updated UpdatedPlaythrough
	is_completed := ps.checkObjectiveIsCompleted(ctx, objective_id)

	query := `UPDATE objective
	SET is_completed = $1
	WHERE objective.id = $2
	RETURNING name, is_completed`

	rows := ps.db.QueryRowContext(ctx, query, is_completed, objective_id)
	err := rows.Err(); if err!= nil{
		return updated, err
	}
	rows.Scan(&updated.Name,
		&updated.Is_Completed,
	)

	return updated, nil
}

func (ps *PlaythroughStore) checkObjectiveIsCompleted(ctx context.Context, objective_id int64)int64{
	var currentStatus int64
	var updatedStatus int64

	query := `SELECT is_completed
	FROM objective
	WHERE objective.id = $1
	`

	rows := ps.db.QueryRowContext(ctx, query, objective_id)
	rows.Scan(&currentStatus)

	switch currentStatus{
		case 1:
			updatedStatus = 0
		case 0: 
			updatedStatus = 1
		default:
			updatedStatus = 0
	}

	return updatedStatus
}