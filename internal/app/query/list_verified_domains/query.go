package query

import (
	"time"
)

type Query struct {
	AccountID string
}

type Item struct {
	Domain     string
	Status     string
	VerifiedAt time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Result struct {
	Items []Item
}
