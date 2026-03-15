package storage_test

import (
	"AICHAT/character"
	"AICHAT/model"
	"AICHAT/ollama"
	"AICHAT/rustcgo/bridge"
	"AICHAT/utils"
	"os"
	"testing"
)

//RUST&&GO Storage

func prepareFullMockData() []model.MemoryMessage {
	//15是存储的数据量
	count := 5000
	msgs := make([]model.MemoryMessage, count)
	for i := 0; i < count; i++ {
		msgs[i] = model.MemoryMessage{
			Role:      "user",
			Content:   "你好，这是一条用于测试存储性能的消息内容。我们要测试二进制和JSON的区别。",
			TimeStamp: 1700000000 + int64(i),
			Type:      "one2one",
		}
	}
	return msgs
}

func prepareVecMockData() model.VectorMemory {
	vec := make([]float32, 1024)
	for i := range vec {
		vec[i] = 0.5
	}
	return model.VectorMemory{
		AiId:      10001,
		StartTime: 1700000000,
		EndTime:   1700001000,
		Summary:   "这是一段关于 AI 对话内容的简短摘要，用于测试向量数据库的写入性能。",
		Vector:    vec,
		Type:      "one2one",
	}
}

// FullMemory
func BenchmarkFullMemory_Go(b *testing.B) {
	if character.Characters == nil {
		character.Characters = make(map[int]*model.Character)
	}
	character.Characters[1001] = &model.Character{ID: 1001}
	msgs := prepareFullMockData()
	aiId := 1001
	chatType := "one2one"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = utils.AppendToFullHistory(aiId, chatType, msgs)
	}
}
func BenchmarkFullMemory_Rust(b *testing.B) {
	msgs := prepareFullMockData()
	path := "./bench_full_rust.bin"
	defer os.Remove(path)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bridge.SaveBatchChats(path, msgs)
	}
}

// VecMemory
func BenchmarkVector_Go_JSONL(b *testing.B) {
	vm := prepareVecMockData()
	// 注意：这里需要你之前实现的 saveToLocal 函数在同一个包或已导入
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ollama.SaveToLocal(vm)
	}
}

func BenchmarkVector_Rust_Binary(b *testing.B) {
	vm := prepareVecMockData()
	path := "./bench_vec_rust.bin"
	defer os.Remove(path)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bridge.SaveVecChat(path, vm)
	}
}
