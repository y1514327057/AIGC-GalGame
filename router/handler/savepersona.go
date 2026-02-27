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
	basePath := filepath.Join("character", req.RoleId)
	//递归创建文件夹
	if err := os.MkdirAll(basePath, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "创建目录失败"})
		return
	}
	//存入立绘+背景
	tmp := fmt.Sprintf("%d-config-one2one.json", req.RoleId)
	configPath := filepath.Join(basePath, tmp)
	//准备数据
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
	personaSavePath := filepath.Join(basePath, "persona.txt")
	if err := os.WriteFile(personaSavePath, []byte(req.Persona), 0644); err != nil {
		c.JSON(500, gin.H{"msg": "保存文件失败"})
		return
	}
	//更新Character中的内容
	characterPath := "character/characters.json"
	var characters []model.Character
	f, err := os.ReadFile(characterPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "ReadFile Error:" + err.Error(),
		})
		return
	}
	if err = json.Unmarshal(f, &characters); err != nil {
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
	for i := range characters {
		if characters[i].ID == roleInt {
			found = true
			characters[i].UserName = req.Name
			characters[i].AvatarUrl = req.AvatarUrl
			break
		}
	}
	//判断是否是新角色
	if !found {
		//character/persona.txt
		personaPath := filepath.Join(basePath, ".txt")
		file, err := os.OpenFile(personaPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
		if err != nil {
			// 这里的错误通常是 basePath 文件夹不存在导致的
			log.Printf("无法创建文件: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		defer file.Close()
		_, err = file.WriteString(req.Persona)
		if err != nil {
			log.Printf("写入失败: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		//memory
		//character/10001-memory-one2one.json
		memoryPath := fmt.Sprintf("character/%d-memory-one2one.json", req.RoleId)
		if err := os.WriteFile(memoryPath, []byte("[]"), 0666); err != nil {
			log.Printf("Memory 创建失败: %v", err)
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		statePath := fmt.Sprintf("character/%d-memory-one2one.json", req.RoleId)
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
			Persona:   personaPath,
		}
		characters = append(characters, newChar)
	}
	newCharacters, err := json.MarshalIndent(characters, "", " ")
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
