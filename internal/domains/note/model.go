package note

import "time"

type Note struct {
	id          string
	title       string
	description string
	createdAt   time.Time
	updatedAt   time.Time
}
