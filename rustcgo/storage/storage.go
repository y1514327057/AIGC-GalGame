package storage

/*
#cgo LDFLAGS: -L../.. -lstorage_engine
#include<stdint.h>
#include<stdlib.h>
#include<stddef.h>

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

int32_t append_full_batch(const char* path,ChatRecordHeader*headers,const char**content,size_t count);
int32_t append_vec(const char* path,VectorHeader *header,const char*summay);
*/
import "C"
import (
	"AICHAT/model"
	"fmt"
	"unsafe"
)

// uint8_t msg_type---->0:one2one,1:story,2:group
// uint8_t role------>0:user,1:assistant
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
