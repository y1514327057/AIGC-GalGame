package model

// WS接受 返回的消息
type WSRequest struct {
	UserId  int    `json:"user_id"`
	AiId    int    `json:"ai_id"`
	Content string `json:"content"`
	Type    string `json:"type"`
}
type WSResponse struct {
	UserId  int    `json:"user_id"`
	AiId    int    `json:"ai_id"`
	Content string `json:"content"`
	Error   string `json:"error,omitempty"`
	Type    string `json:"type"`
}
