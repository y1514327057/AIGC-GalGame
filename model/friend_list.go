package model

// 好友列表加载
type FriendList struct {
	Id        int    `json:"id"`
	UserName  string `json:"user_name"`
	AvatarUrl string `json:"avatar_url"`
}
