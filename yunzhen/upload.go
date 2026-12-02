package yunzhen

import (
	"fmt"
	"os"
)

// UploadFile 表示待上传的文件。
type UploadFile struct {
	// Filename 上传时使用的文件名，为空则按字段名兜底
	Filename string
	// Data 文件二进制内容
	Data []byte
}

// FileFromPath 读取本地文件构造 UploadFile。
//
// 示例：
//
//	img, err := yunzhen.FileFromPath("./tongue.png")
//	if err != nil {
//	    log.Fatal(err)
//	}
func FileFromPath(path string) (*UploadFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("yunzhen: 读取文件 %s 失败: %w", path, err)
	}
	return &UploadFile{Filename: path, Data: data}, nil
}

// FileFromBytes 使用内存数据构造 UploadFile。
//
// 示例：
//
//	f := yunzhen.FileFromBytes("tongue.png", rawBytes)
func FileFromBytes(filename string, data []byte) *UploadFile {
	return &UploadFile{Filename: filename, Data: data}
}
