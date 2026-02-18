package llm

import (
    "fmt"
    "time"
)

// BuildTimePrompt 将当前时间构造为 AI 易读的系统提示词
func BuildTimePrompt() string {
    now := time.Now()
    // 建议格式：2026-02-18 21:30 星期三
    // 这种格式能让 AI 快速定位当前的时空背景
    weekday := []string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
    
    return fmt.Sprintf(
        "【当前环境时间校准】\n当前时间：%s %s\n(请根据此时间判断角色的问候语及作息逻辑)",
        now.Format("2006-01-02 15:04"),
        weekday[now.Weekday()],
    )
}