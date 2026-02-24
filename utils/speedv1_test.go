package utils

import (
	"AICHAT/rustcgo"
	"math/rand/v2"
	"testing"
)

func genRandomVector(dim int) []float32 {
	v := make([]float32, dim)
	for i := 0; i < dim; i++ {
		v[i] = rand.Float32()
	}
	return v
}

// 测试 Go 原生版本的速度
func BenchmarkGoCosine(b *testing.B) {
	dim := 768 // 假设是 DeepSeek 或 Ollama 常用的向量维度
	v1 := genRandomVector(dim)
	v2 := genRandomVector(dim)

	b.ResetTimer() // 重置计时器，剔除生成向量的时间
	for i := 0; i < b.N; i++ {
		// 这里调用你之前的原生 Go 函数
		// 如果你还没删的话，请确保名字对应
		CosineSimilarity(v1, v2)
	}
}

// 测试 Rust DLL 版本的速度
func BenchmarkRustCosine(b *testing.B) {
	dim := 768
	v1 := genRandomVector(dim)
	v2 := genRandomVector(dim)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 调用通过 CGO 连接的 Rust 函数
		rustcgo.SchwiConsine(v1, v2)
	}
}

func BenchmarkSearch500_Go(b *testing.B) {
	dim := 768
	query := genRandomVector(dim)
	// 预生成500条记忆
	database := make([][]float32, 500)
	for i := 0; i < 500; i++ {
		database[i] = genRandomVector(dim)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟 Go 的检索过程
		for j := 0; j < 500; j++ {
			CosineSimilarity(query, database[j])
		}
	}
}
func BenchmarkSearch500_Rust(b *testing.B) {
	dim := 768
	query := genRandomVector(dim)
	database := make([][]float32, 500)
	for i := 0; i < 500; i++ {
		database[i] = genRandomVector(dim)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟目前 Rust 的检索过程（依然有500次过路费）
		for j := 0; j < 500; j++ {
			rustcgo.SchwiConsine(query, database[j])
		}
	}
}
