package model

// AI返回的格式
type DeepSeekResponse struct {
	Text    string     `json:"text"`
	Emotion string     `json:"emotion"`
	Name    string     `json:"name"`
	Status  string     `json:"status"`
	Outfit  string     `json:"outfit"`
	Pose    string     `json:"pose"`
	Body    string     `json:"body"`
	Time    TimeStruct `json:"time"`
}
