package model

import "time"

type One2oneSavePersona struct {
	Schema      int          `json:"schema,omitempty"`
	RoleId      string       `json:"roleId,omitempty"`
	Name        string       `json:"name,omitempty"`
	AvatarUrl   string       `json:"avatarUrl"`
	Persona     string       `json:"persona,omitempty"`
	UpdatedAt   time.Time    `json:"updatedAt"`
	Sprites     []Sprite     `json:"sprites"`
	Backgrounds []BackGround `json:"backgrounds"`
}
type Sprite struct {
	Id    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
}
type BackGround struct {
	Id    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
}
