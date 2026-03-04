package vec_test

import (
	"AICHAT/rustcgo/bridge"
	"AICHAT/utils"
	"math/rand"
	"testing"
)

const dim = 1024
const num = 1000

func setupData() ([]float32, []float32) {
	query := make([]float32, dim)
	targets := make([]float32, dim*num)
	for i := 0; i < dim; i++ {
		query[i] = rand.Float32()
	}
	for i := 0; i < dim*num; i++ {
		targets[i] = rand.Float32()
	}
	return query, targets
}
func BenchmarkCosineCalculation(b *testing.B) {
	query, targets := setupData()
	b.Run("Go-Original-Scalar", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for t := 0; t < num; t++ {
				_ = utils.CosineSimilarity(query, targets[t*dim:(t+1)*dim])
			}
		}
	})
	// b.Run("Rust-V1-Base", func(b *testing.B) {
	// 	b.ResetTimer()
	// 	for i := 0; i < b.N; i++ {
	// 		_ = v1.CallScalarV1(query, targets, dim)
	// 	}
	// })
	// b.Run("Rust-V1-BaseSIMD", func(b *testing.B) {
	// 	b.ResetTimer()
	// 	for i := 0; i < b.N; i++ {
	// 		_ = v1.CallSIMDV1(query, targets, dim)
	// 	}
	// })
	b.Run("Rust-V2-Base", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = bridge.CallScalarV2(query, targets, dim)
		}
	})
	b.Run("Rust-V2-BaseSIMD", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = bridge.CallSIMDV2(query, targets, dim)
		}
	})
}
