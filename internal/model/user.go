package model

import "time"

type User struct {
	ID        int64
	Email     string
	Username  string
	CreatedAt time.Time
}

type CreateUser struct {
	Email    string
	Username string
	Password string
}

type LoginUser struct {
	Email         string
	PlainPassword string
}

type UserProfile struct {
	Email     string
	Username  string
	CreatedAt string
}
