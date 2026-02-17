package model

type Character struct {
	ID             int    `json:"id"`
	UserName       string `json:"username"`
	AvatarUrl      string `json:"avatar_url"`
	Persona        string `json:"persona"`
	Memory         string `json:"memory"`
	PersonaContent string `json:"-"`
}
