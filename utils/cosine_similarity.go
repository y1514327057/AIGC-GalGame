package utils

import (
	"AICHAT/model"
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
)

// Score > 0.7：非常有关系，注入上下文。
// 0.5 < Score < 0.7：可能有关系，可以写成“你可能还记得...”。
// Score < 0.5：完全没关系，直接丢弃，不干扰 AI。0
func SelectFromVector(aiId int, charName string, chatType string, queryVec []float32) (string, float64) {
	filePath := fmt.Sprintf("./vectorDB/%d-%s/vector-%s.json", aiId, charName, chatType)
	file, err := os.Open(filePath)
	if err != nil {
		// 如果文件不存在，说明还没有长期记忆，直接返回
		return "", 0
	}
	defer file.Close()
	var bestSummary string
	var maxScore float64 = -1.0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var vm model.VectorMemory
		if err := json.Unmarshal(scanner.Bytes(), &vm); err != nil {
			continue
		}
		//计算余弦相似度
		score := CosineSimilarity(queryVec, vm.Vector)
		if score > maxScore {
			maxScore = score
			bestSummary = vm.Summary
		}
	}
	if maxScore < 0.65 {
		return "", maxScore
	}
	return bestSummary, maxScore
}
func CosineSimilarity(a, b []float32) float64 {
	//----AB/Sqrt(A)Sqrt(B)
	if len(a) != len(b) {
		return 0
	}
	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
