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
type VectorMemory struct {
	AiId      int       `json:"ai_id"`
	FileName  string    `json:"file_name"`
	Summary   string    `json:"summary"` // gemma3 生成的总结文本
	Type      string    `json:"type"`
	Vector    []float32 `json:"vector"`     // nomic-embed-text 生成的 768 维向量
	StartTime int64     `json:"start_time"` // 这一旬对话的起始时间
	EndTime   int64     `json:"end_time"`   // 这一旬对话的结束时间
}
