package character

import (
	"AICHAT/model"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

var Characters map[int]*model.Character

func InitCharacterConfig() error {
	//人物路径
	configPath := "character/characters.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("Read CharacterFile Failed")
		return err
	}
	var charactersConfig struct {
		Characters []model.Character `json:"characters"`
	}
	if err := json.Unmarshal(data, &charactersConfig); err != nil {
		log.Printf("Unmarshal Character Failed")
		return err
	}
	if Characters == nil {
		Characters = make(map[int]*model.Character)
	}
	//判断是否有空->需要写入
	isModified := false
	for i := range charactersConfig.Characters {
		char := &charactersConfig.Characters[i]
		//文件夹路径
		charDir := "character/" + char.FileName
		if _, err := os.Stat(charDir); os.IsNotExist(err) {
			log.Printf("未找到当前文件夹,自动创建中....%s", charDir)
			if err := os.MkdirAll(charDir, 0755); err != nil {
				log.Printf("创建文件夹失败: %v", err)
				continue
			}
		}
		if char.Persona == "" {
			char.Persona = char.FileName + ".txt"
			isModified = true
		}
		if char.Memory == "" {
			char.Memory = char.FileName + "-memory.json"
			isModified = true
		}
		if char.State == "" {
			char.State = char.FileName + "-state.json"
			isModified = true
		}
		pPath := charDir + "/" + char.Persona
		mPath := charDir + "/" + char.Memory
		sPath := charDir + "/" + char.State
		//如果没有就自动生成
		//人设
		if _, err := os.Stat(pPath); os.IsNotExist(err) {
			os.WriteFile(pPath, []byte(fmt.Sprintf("你是%s。", char.UserName)), 0644)
		}
		//记忆
		if _, err := os.Stat(mPath); os.IsNotExist(err) {
			os.WriteFile(mPath, []byte("[]"), 0644)
		}
		//状态
		if _, err := os.Stat(sPath); os.IsNotExist(err) {
			//默认状态
			defaultState := model.DefaultState(char.UserName)
			stateBytes, err := json.MarshalIndent(defaultState, "", "  ")
			if err != nil {
				log.Printf("序列化默认状态失败: %v", err)
				// 兜底写入一个空对象，防止程序卡死
				stateBytes = []byte("{}")
			}
			err = os.WriteFile(sPath, stateBytes, 0644)
			if err != nil {
				log.Printf("写入状态文件失败: %v", err)
			} else {
				log.Printf("已为角色 [%s] 创建初始状态文件: %s", char.UserName, sPath)
			}
		}
		//加载内容
		pData, err := os.ReadFile(pPath)
		if err != nil {
			log.Printf("Load Persona file failed for %s at %s: %v\n", char.UserName, pPath, err)
			// 这里可以选择跳过这个角色继续，或者直接返回错误
			continue
		}
		char.PersonaContent = string(pData)
		Characters[char.ID] = char
	}
	if isModified {
		newJson, err := json.MarshalIndent(charactersConfig, "", "  ")
		if err == nil {
			err = os.WriteFile(configPath, newJson, 0644)
			if err != nil {
				log.Printf("回写 characters.json 失败: %v", err)
			} else {
				log.Println("已更新 characters.json 中的空路径字段")
			}
		}
	}
	fmt.Print("Init Characters Persona Successfully\n")
	return nil
}

func GetCharacterConfig(id int) (*model.Character, error) {
	if char, ok := Characters[id]; ok {
		return char, nil
	}
	return nil, fmt.Errorf("未找到ID为 %d 的角色", id)
}
