package models

import "time"

type User struct {
	id           int64
	email        string
	passwordHash string
	createdAt    time.Time
}
