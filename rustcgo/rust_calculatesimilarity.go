package rustcgo

/*
#cgo LDFLAGS: -L${SRCDIR}/../lib -lschwi_logic
#include <stdlib.h>

float schwi_cosine_similarity(float* a, size_t len_a, float* b, size_t len_b);
*/
import "C"

import "unsafe"

func SchwiConsine(v1, v2 []float32) float32 {
	if len(v1) == 0 || len(v1) != len(v2) {
		return 0.0
	}
	ptr1 := (*C.float)(unsafe.Pointer(&v1[0]))
	ptr2 := (*C.float)(unsafe.Pointer(&v2[0]))
	//执行跨语言调用
	res := C.schwi_cosine_similarity(
		ptr1, C.size_t(len(v1)),
		ptr2, C.size_t(len(v2)),
	)
	return float32(res)
}
