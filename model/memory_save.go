package model

// 记忆存储
type MemoryMessage struct {
	Role      string `json:"role,omitempty"`
	Content   string `json:"content,omitempty"`
	TimeStamp int64  `json:"time_stamp,omitempty"`
	Type      string `json:"type,omitempty"`
}

type MemoryLoading struct {
	AiId       int    `json:"ai_id,omitempty"`
	Type       string `json:"type,omitempty"`
	BeforeTime int64  `json:"before_time,omitempty"`
}
