package dto

import "time"

type ErrorResponse struct {
	Error string `json:"error"`
}

type ServiceStatus struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type PingResponse struct {
	Status   string          `json:"status"`
	Services []ServiceStatus `json:"services"`
}

type Slug struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

type Slugs struct {
	Slugs []Slug `json:"subscriptions"`
}

type SubscribeResponse struct {
	Status string `json:"status"`
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
}

type Repo struct {
	Name        string    `json:"full_name"`
	Description string    `json:"description"`
	Stars       int       `json:"stars"`
	Forks       int       `json:"forks"`
	CreatedAt   time.Time `json:"created_at"`
}

type Repos struct {
	Repos []Repo `json:"repositories"`
}
