package domain

import "time"

type User struct {
	ID                  string
	PreferredUsername   string
	Name                string
	GivenName           string
	FamilyName          string
	Nickname            string
	Email               string
	EmailVerified       bool
	PhoneNumber         string
	PhoneNumberVerified bool
	AvatarURL           string
	UpdatedAt           time.Time
}
