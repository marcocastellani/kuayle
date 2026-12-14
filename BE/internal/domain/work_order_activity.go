package domain

import "github.com/google/uuid"

type WorkOrderActivity struct {
	ID         uuid.UUID `json:"id" db:"id"`
	Identifier string    `json:"identifier" db:"identifier"`
	Title      string    `json:"title" db:"title"`
	Status     string    `json:"status" db:"status"`
}

type WorkOrderPersonHours struct {
	AuthorID   uuid.UUID `json:"author_id" db:"author_id"`
	AuthorName string    `json:"author_name" db:"author_name"`
	Minutes    int64     `json:"minutes" db:"minutes"`
}

type WorkOrderActuals struct {
	TotalMinutes int64                  `json:"total_minutes"`
	People       []WorkOrderPersonHours `json:"people"`
}
