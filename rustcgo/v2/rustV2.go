package v2

/*
#cgo LDFLAGS: -L../../lib -lschwi_logic_v2
#include <stddef.h>

void cosine_scalar_v2(float* q, size_t dim, float* t, size_t num, float* r);
void cosine_simd_candidate_v2(float* q, size_t dim, float* t, size_t num, float* r);
*/
import "C"

// RUSTFLAGS="-C target-cpu=native" cargo build --release
// Go 封装：调用基础版
func CallScalarV2(query []float32, targets []float32, dim int) []float32 {
	num := len(targets) / dim
	results := make([]float32, num)
	C.cosine_scalar_v2(
		(*C.float)(&query[0]),
		C.size_t(dim),
		(*C.float)(&targets[0]),
		C.size_t(num),
		(*C.float)(&results[0]),
	)
	return results
}

// Go 封装：调用迭代器优化版
func CallSIMDV2(query []float32, targets []float32, dim int) []float32 {
	num := len(targets) / dim
	results := make([]float32, num)
	C.cosine_simd_candidate_v2(
		(*C.float)(&query[0]),
		C.size_t(dim),
		(*C.float)(&targets[0]),
		C.size_t(num),
		(*C.float)(&results[0]),
	)
	return results
}
