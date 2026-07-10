package query

import (
	"time"
)

type Query struct {
	AccountID string
	Domain    string
}

type Result struct {
	Domain     string
	Status     string
	VerifiedAt *time.Time
}
