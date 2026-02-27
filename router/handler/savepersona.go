package handler

import (
	"AICHAT/model"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
)

// One2one 保存/更新
func SavePersona(c *gin.Context) {
	var req model.One2oneSavePersona
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "InValid Format for SavePersona",
		})
		return
	}
	//基础路径
	//character/10001
	basePath := filepath.Join("character", req.RoleId)
	//递归创建文件夹
	if err := os.MkdirAll(basePath, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "创建目录失败"})
		return
	}
	//存入config.json
	configName := fmt.Sprintf("%s-config-one2one.json", req.RoleId)
	configPath := filepath.Join(basePath, configName)
	configData := map[string]interface{}{
		"sprites":     req.Sprites,
		"backgrounds": req.Backgrounds,
	}
	configBytes, err := json.MarshalIndent(configData, "", " ")
	if err != nil {
		c.JSON(500, gin.H{
			"msg": "Marshal Failed" + err.Error(),
		})
		return
	}
	if err = os.WriteFile(configPath, configBytes, 0644); err != nil {
		c.JSON(500, gin.H{
			"msg": "WriteFile Failed" + err.Error(),
		})
		return
	}
	//存入人格
	//character/10001
	personaFileName := fmt.Sprintf("%s.txt", req.RoleId)
	personaSavePath := filepath.Join(basePath, personaFileName)
	if err := os.WriteFile(personaSavePath, []byte(req.Persona), 0644); err != nil {
		c.JSON(500, gin.H{"msg": "保存文件失败"})
		return
	}
	//更新Character中的内容
	characterPath := "character/characters.json"
	type CharacterWrapper struct {
		Characters []model.Character `json:"characters"`
	}
	var wrapper CharacterWrapper
	f, err := os.ReadFile(characterPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "ReadFile Error:" + err.Error(),
		})
		return
	}
	if err = json.Unmarshal(f, &wrapper); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Unmarshal Characters Error:" + err.Error(),
		})
		return
	}
	roleInt, err := strconv.Atoi(req.RoleId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Strconv Error:" + err.Error(),
		})
		return
	}
	found := false
	for i := range wrapper.Characters {
		if wrapper.Characters[i].ID == roleInt {
			found = true
			wrapper.Characters[i].UserName = req.Name
			wrapper.Characters[i].AvatarUrl = req.AvatarUrl
			break
		}
	}
	if !found {
		//memory
		//character/10001/10001-memory-one2one.json
		memoryPath := filepath.Join(basePath, fmt.Sprintf("%s-memory-one2one.json", req.RoleId))
		statePath := filepath.Join(basePath, fmt.Sprintf("%s-state-one2one.json", req.RoleId))
		if err := os.WriteFile(memoryPath, []byte("[]"), 0666); err != nil {
			log.Printf("Memory 创建失败: %v", err)
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if err := os.WriteFile(statePath, []byte("{}"), 0666); err != nil {
			log.Printf("State 创建失败: %v", err)
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		//state
		newChar := model.Character{
			ID:        roleInt,
			UserName:  req.Name,
			AvatarUrl: req.AvatarUrl,
			Persona:   personaFileName,
		}
		wrapper.Characters = append(wrapper.Characters, newChar)
	}
	newCharacters, err := json.MarshalIndent(wrapper, "", " ")
	if err != nil {
		c.JSON(500, gin.H{"msg": "序列化配置失败"})
		return
	}
	if err := os.WriteFile(characterPath, newCharacters, 0644); err != nil {
		c.JSON(500, gin.H{"msg": "更新配置文件失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "保存成功"})
}
