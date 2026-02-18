package model

//做状态机
type CurrentState struct {
	Identity IdentityState `json:"identity"`
	Runtime  RuntimeState  `json:"runtime"`
	Physical PhysicalState `json:"physical"`
}
type IdentityState struct {
	Name string `json:"name"`
}

type RuntimeState struct {
	Status  string     `json:"status"` // online/offline/sleep
	CurTime TimeStruct `json:"curtime"`
}
type TimeStruct struct {
	Year    int    `json:"year"`
	Month   int    `json:"month"`
	Day     int    `json:"day"`
	Hour    int    `json:"hour"`
	Minute  int    `json:"minute"`
	WeekDay string `json:"weekday"`
}
type PhysicalState struct {
	Emotion string `json:"emotion"`
	Outfit  string `json:"outfit"`
	Pose    string `json:"pose"`
	Body    string `json:"body"`
}

func DefaultState(name string) CurrentState {
	return CurrentState{
		Identity: IdentityState{
			Name: name,
		},
		Runtime: RuntimeState{
			Status: "online",
		},
		Physical: PhysicalState{
			Emotion: "calm",
			Outfit:  "无",
			Pose:    "站立",
			Body:    "机体运行稳定，核心温度 36.5℃",
		},
	}
}
