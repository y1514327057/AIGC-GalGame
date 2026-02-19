package model

import "time"

// 状态机
// 当前角色状态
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
	now := time.Now()
	return CurrentState{
		Identity: IdentityState{
			Name: name,
		},
		Runtime: RuntimeState{
			Status: "online",
			CurTime: TimeStruct{
				Year:    now.Year(),
				Month:   int(now.Month()), // time.Month 是个枚举，需要转为 int
				Day:     now.Day(),
				Hour:    now.Hour(),
				Minute:  now.Minute(),
				WeekDay: getChineseWeekDay(now.Weekday()), // 获取星期几的英文名称
			},
		},
		Physical: PhysicalState{
			Emotion: "calm",
			Outfit:  "无",
			Pose:    "站立",
			Body:    "温度 36.5℃",
		},
	}
}
func getChineseWeekDay(d time.Weekday) string {
	weeks := []string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
	return weeks[d]
}
