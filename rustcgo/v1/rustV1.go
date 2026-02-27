package v1

/*
#cgo LDFLAGS: -L../../lib -lschwi_logic
#include<stddef.h>
void cosine_scalar_v1(float* q,size_t dim,float*t,size_t num,float*r);
void cosine_simd_candidate_v1(float* q, size_t dim, float* t, size_t num, float* r);
*/
import "C"

// Cargo build --release
func CallScalarV1(query []float32, targets []float32, dim int) []float32 {
	num := len(targets) / dim
	results := make([]float32, num)
	C.cosine_scalar_v1(
		(*C.float)(&query[0]),
		C.size_t(dim),
		(*C.float)(&targets[0]),
		C.size_t(num),
		(*C.float)(&results[0]),
	)
	return results
}
func CallSIMDV1(query []float32, targets []float32, dim int) []float32 {
	num := len(targets) / dim
	results := make([]float32, num)
	C.cosine_simd_candidate_v1(
		(*C.float)(&query[0]),
		C.size_t(dim),
		(*C.float)(&targets[0]),
		C.size_t(num),
		(*C.float)(&results[0]),
	)
	return results
}
