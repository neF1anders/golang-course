package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidSlug          = errors.New("owner and repo are required")
	ErrRepositoryNotFound   = errors.New("repository not found on GitHub")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrSubscriptionExists   = errors.New("subscription already exists")
	ErrUpstreamRateLimited  = errors.New("GitHub rate limit exceeded, try again later")
	ErrServiceUnavailable   = errors.New("service unavailable")
	ErrUpstreamFailure      = errors.New("upstream service failed")
)

type Slug struct {
	Owner string
	Repo  string
}

func (s Slug) Valid() bool {
	return s.Owner != "" && s.Repo != ""
}

type Repo struct {
	Name        string
	Description string
	Stars       int
	Forks       int
	CreatedAt   time.Time
}

type HealthStatus string

const (
	HealthUp   HealthStatus = "up"
	HealthDown HealthStatus = "down"
)

type ServiceHealth struct {
	Name   string
	Status HealthStatus
}
