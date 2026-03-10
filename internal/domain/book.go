package domain

import (
	"time"

	"github.com/google/uuid"
)

type BookModel struct {
	Id       uuid.UUID
	Name     string
	Author   string
	NumPages int
	IsRead   bool
	AddedAt  time.Time
	ReadAt   *time.Time
}
