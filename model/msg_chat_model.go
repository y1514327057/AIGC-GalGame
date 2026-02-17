package model

type MsgChat struct {
	Text    string `json:"text"`
	Emotion string `json:"emotion"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Outfit  string `json:"outfit"`
	Pose    string `json:"pose"`
	Body    string `json:"body"`
}
