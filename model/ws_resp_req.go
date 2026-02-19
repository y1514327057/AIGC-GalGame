package model

type WSRequest struct {
	UserId  int    `json:"user_id"`
	AiId    int    `json:"ai_id"`
	Content string `json:"content"`
}
type WSResponse struct {
	UserId  int    `json:"user_id"`
	AiId    int    `json:"ai_id"`
	Content string `json:"content"`
	Error   string `json:"error,omitempty"`
}
