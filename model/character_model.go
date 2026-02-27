package model

// 人物
type Character struct {
	ID             int    `json:"id"` //等同于AiId
	UserName       string `json:"username"`
	AvatarUrl      string `json:"avatar_url"`
	Persona        string `json:"persona"`
	PersonaContent string `json:"-"`
}
