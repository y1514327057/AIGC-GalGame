package qqbot

type QQEvent struct {
	// QQEvent 代表 NapCat 上报的原始 JSON 结构
	SelfId      int64  `json:"self_id"`      // 机器人自己的QQ
	UserId      int64  `json:"user_id"`      // 发送者QQ
	MessageType string `json:"message_type"` // group 或 private
	GroupId     int64  `json:"group_id"`     // 群号
	RawMessage  string `json:"raw_message"`  // 原始文本内容
	PostType    string `json:"post_type"`    // 必须是 message
	// 因为你选了 Array 格式，这是最核心的数组
	Message []struct {
		Type string            `json:"type"` // text, at, image 等
		Data map[string]string `json:"data"`
	} `json:"message"`
	Sender struct {
		Nickname string `json:"nickname"`
		Card     string `json:"card"` // 群名片
	} `json:"sender"`
}
