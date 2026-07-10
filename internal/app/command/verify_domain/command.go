package command

import (
	"time"
)

type Command struct {
	AccountID string
	Domain    string
}

type Result struct {
	Domain     string
	Status     string
	VerifiedAt *time.Time
}
