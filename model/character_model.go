package model

// 人物
type Character struct {
	ID             int    `json:"id"` //等同于AiId
	FileName       string `json:"filename"`
	UserName       string `json:"username"`
	AvatarUrl      string `json:"avatar_url"`
	Persona        string `json:"persona"`
	Memory         string `json:"memory"`
	State          string `json:"state"`
	PersonaContent string `json:"-"`
}
