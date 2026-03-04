package bridge

/*
#cgo LDFLAGS: -L../.. -lsearchrust
#include <stddef.h>
#include<stdint.h>
#include<stdlib.h>

typedef struct{
	uint8_t role;
	uint8_t msg_type;
	int64_t timestamp;
	uint32_t content_len;
}ChatRecordHeader;

typedef struct{
	int32_t ai_id;
	int64_t  start_time;
	int64_t  end_time;
	uint32_t summary_len;
	float vector[1024];
}VectorHeader;

//余弦计算
//void cosine_scalar_v2(float* q, size_t dim, float* t, size_t num, float* r);
void cosine_simd_candidate_v2(float* q, size_t dim, float* t, size_t num, float* r);
//冷记忆追加
int32_t append_full_batch(const char* path,ChatRecordHeader*headers,const char**content,size_t count);
//向量记忆
int32_t append_vec(const char* path,VectorHeader *header,const char*summary);
//冷记忆搜索
int32_t load_history_ffi(const char *path,int64_t search_time,size_t limit,char *res_buf,size_t max_len);
//向量搜索
float search_vector_in_file(const char *path,const float*query_ptr,size_t dim,float threshold,char *res_buf,size_t	max_len);
*/
import "C"

import (
	"AICHAT/model"
	"encoding/json"
	"fmt"
	"unsafe"
)

// RUSTFLAGS="-C target-cpu=native" cargo build --release
// Go 封装：调用基础版
//func CallScalarV2(query []float32, targets []float32, dim int) []float32 {
//	num := len(targets) / dim
//	results := make([]float32, num)
//	C.cosine_scalar_v2(
//		(*C.float)(&query[0]),
//		C.size_t(dim),
//		(*C.float)(&targets[0]),
//		C.size_t(num),
//		(*C.float)(&results[0]),
//	)
//	return results
//}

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
func SaveBatchChats(path string, goMsgs []model.MemoryMessage) error {
	count := len(goMsgs)
	if count == 0 {
		return nil
	}
	//构建C风格的车头
	cHeaders := make([]C.ChatRecordHeader, count)
	//构建C风格的车厢
	content := make([]string, count)
	for i, msg := range goMsgs {
		// "user" -> 0, "assistant" -> 1
		if msg.Role == "user" {
			cHeaders[i].role = C.uint8_t(0)
		} else {
			cHeaders[i].role = C.uint8_t(1)
		}
		// 映射消息类型 (0:one2one, 1:story, 2:group)
		switch msg.Type {
		case "one2one":
			cHeaders[i].msg_type = C.uint8_t(0)
		case "story":
			cHeaders[i].msg_type = C.uint8_t(1)
		case "group":
			cHeaders[i].msg_type = C.uint8_t(2)
		default:
			cHeaders[i].msg_type = C.uint8_t(255)
		}
		cHeaders[i].timestamp = C.int64_t(msg.TimeStamp)
		cHeaders[i].content_len = C.uint32_t(len(msg.Content))
		//填充content
		content[i] = msg.Content
	}
	return batchSaveFull(path, cHeaders, content)
}

// 转换类型、管理 C 内存、调用函数
// CGO调用
func batchSaveFull(path string, headers []C.ChatRecordHeader, content []string) error {
	count := len(headers)
	if count == 0 {
		return nil
	}
	//转路径
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	//准备字符串数组
	//cStrs := make([]*C.char, count)
	//for i, s := range content {
	//	cptr := C.CString(s)
	//	cStrs[i] = cptr
	//	defer C.free(unsafe.Pointer(cptr))
	//}
	//手动分配指针数组
	//专门用来探测指针类型**在当前系统下的字节宽度
	ptrSize := unsafe.Sizeof((*C.char)(nil))
	cPtrArray := C.malloc(C.size_t(uintptr(count) * ptrSize))
	defer C.free(cPtrArray)
	//C内存转换成Go课操作的指针数组
	cStrs := (*[1 << 28]*C.char)(cPtrArray)[:count:count]
	//创建CString
	//TODO 还有可优化的方案 零拷贝
	for i, s := range content {
		cptr := C.CString(s)
		cStrs[i] = cptr
	}
	defer func() {
		for _, ptr := range cStrs {
			C.free(unsafe.Pointer(ptr))
		}
	}()
	//FFI
	ret := C.append_full_batch(cPath, &headers[0], &cStrs[0], C.size_t(count))
	if ret != 0 {
		return fmt.Errorf("rust storage engine error code: %d", ret)
	}
	return nil
}
func SaveVecChat(path string, vm model.VectorMemory) error {
	var header C.VectorHeader
	//转换
	header.ai_id = C.int32_t(vm.AiId)
	header.start_time = C.int64_t(vm.StartTime)
	header.end_time = C.int64_t(vm.EndTime)
	header.summary_len = C.uint32_t(len(vm.Summary))
	//填充向量
	//for i := 0; i < 1024 && i < len(vm.Vector); i++ {
	//	header.vector[i] = C.float(vm.Vector[i])
	//}
	//内存拷贝替代循环赋值
	cVecSlice := (*[1024]C.float)(unsafe.Pointer(&header.vector))[:]
	//vm.Vector是1024
	for i := 0; i < len(vm.Vector) && i < 1024; i++ {
		cVecSlice[i] = C.float(vm.Vector[i])
	}
	return saveVector(path, &header, vm.Summary)
}
func saveVector(path string, head *C.VectorHeader, summary string) error {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	cSummary := C.CString(summary)
	defer C.free(unsafe.Pointer(cSummary))
	ret := C.append_vec(cPath, head, cSummary)
	if ret != 0 {
		return fmt.Errorf("rust save vector error: %d", ret)
	}
	return nil
}

// 冷记忆搜索
func LoadHistory(path string, searchTime int64, limit int) ([]model.MemoryMessage, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	//申请缓冲区 用于记录
	maxLen := 256 * 1024
	buf := (*C.char)(C.malloc(C.size_t(maxLen)))
	defer C.free(unsafe.Pointer(buf))
	//FFI
	actualLen := C.load_history_ffi(
		cPath, C.int64_t(searchTime), C.size_t(limit), buf, C.size_t(maxLen))
	if actualLen < 0 {
		return nil, fmt.Errorf("rust load_history failed:%d", actualLen)
	}
	//拿到了buf
	//转换数据
	jsonData := C.GoBytes(unsafe.Pointer(buf), C.int(actualLen))
	//解析
	type rustHistoryItem struct {
		Role      uint8  `json:"role"`
		MsgType   uint8  `json:"msg_type"`
		Timestamp int64  `json:"timestamp"`
		Content   string `json:"content"`
	}
	var tmp []rustHistoryItem
	if err := json.Unmarshal(jsonData, &tmp); err != nil {
		return nil, fmt.Errorf("解析历史记录 JSON 失败: %v, 原始数据: %s", err, string(jsonData))
	}
	//再转成memoryMessage
	// 预分配容量，避免扩容
	results := make([]model.MemoryMessage, 0, len(tmp))
	for _, item := range tmp {
		results = append(results, model.MemoryMessage{
			Role:      roleToString(item.Role),
			Content:   item.Content,
			TimeStamp: item.Timestamp,
			Type:      msgTypeToString(item.MsgType),
		})
	}
	return results, nil
}
func roleToString(r uint8) string {
	switch r {
	case 0:
		return "user"
	case 1:
		return "assistant"
	default:
		return "unknown"
	}
}

func msgTypeToString(t uint8) string {
	switch t {
	case 0:
		return "one2one"
	case 1:
		return "story"
	case 2:
		return "group"
	default:
		return "unknown"
	}
}

// 向量搜索
func SearchVec(path string, queryVec []float32, threshold float32) (float32, string) {
	if len(queryVec) != 1024 {
		return -1.0, "维度错误"
	}
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	//申请缓冲区
	maxLen := 4096
	buf := (*C.char)(C.malloc(C.size_t(maxLen)))
	defer C.free(unsafe.Pointer(buf))
	//FFI
	score := C.search_vector_in_file(
		cPath,
		(*C.float)(&queryVec[0]),
		C.size_t(len(queryVec)),
		C.float(threshold),
		buf,
		C.size_t(maxLen),
	)
	if float32(score) < 0 {
		return float32(score), ""
	}
	summary := C.GoString(buf)
	return float32(score), summary
}
