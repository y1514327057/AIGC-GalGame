package handler

import (
	"AICHAT/character"
	"AICHAT/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetFriends(c *gin.Context) {
	var friends []model.FriendList
	for _, c := range character.Characters {
		friends = append(friends, model.FriendList{
			Id:        c.ID,
			UserName:  c.UserName,
			AvatarUrl: c.AvatarUrl,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data": friends,
	})
}
