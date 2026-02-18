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
	data, err := os.ReadFile("character/characters.json")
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
	for i := range charactersConfig.Characters {
		char := &charactersConfig.Characters[i]
		//性格路径
		pPath := "character/" + char.FileName + "/" + char.Persona
		//加载
		pData, err := os.ReadFile(pPath)
		if err != nil {
			log.Printf("Load Persona file failed for %s at %s: %v\n", char.UserName, pPath, err)
			// 这里可以选择跳过这个角色继续，或者直接返回错误
			continue
		}
		char.PersonaContent = string(pData)
		Characters[char.ID] = char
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
