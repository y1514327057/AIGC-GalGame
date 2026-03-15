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
	//判断是否要输出
	//对于断句等
	IsFinal bool `json:"is_final"`
}
