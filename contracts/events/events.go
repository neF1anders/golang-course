package events

import "time"

const CommandCollectAll = "collect_all"

type CollectCommand struct {
	Command string `json:"command"`
}

type Repository struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Stars       int       `json:"stars"`
	Forks       int       `json:"forks"`
	CreatedAt   time.Time `json:"created_at"`
}

type CollectResult struct {
	Repositories []Repository `json:"repositories"`
}
