package domain

import "errors"

var (
	ErrInvalidSlug          = errors.New("owner and repo are required")
	ErrSubscriptionExists   = errors.New("subscription already exists")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrRepositoryNotFound   = errors.New("repository not found on GitHub")
	ErrGitHubRateLimited    = errors.New("GitHub rate limit exceeded")
	ErrGitHubUnavailable    = errors.New("GitHub is unavailable")
)
