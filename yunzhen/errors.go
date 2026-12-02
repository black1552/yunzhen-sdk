package yunzhen

import (
	"errors"
	"fmt"
)

// CodeSuccess 是平台成功码。
const CodeSuccess = 0

// 常用平台错误码，完整列表见 docs/09-error-codes.md。
const (
	CodeMethodNotSupported  = 1002001
	CodeParamInvalid        = 1008997
	CodeInternalError       = 1009999
	CodeTokenInvalid        = 1200001
	CodeUntrustedClient     = 1200006
	CodeAppDisabled         = 1200009
	CodeOutIDEmpty          = 2609001
	CodeOutIDExists         = 2609002
	CodeFileNotFound        = 2609003
	CodeUploadFailed        = 2609004
	CodeAESDecryptFailed    = 2609015
	CodeRSASignFailed       = 2609017
	CodeSignatureEmpty      = 2609018
	CodeEncryptDataEmpty    = 2609019
	CodeDecryptJSONInvalid  = 2609020
	CodeTaskNotFound        = 2609021
	CodePreTaskNotFound     = 2609022
	CodePreTaskNotFinished  = 2609027
	CodePreTaskFailed       = 2609028
	CodeDiseaseCodeInvalid  = 2609042
	CodeDiseaseCodeNotOwned = 2600063
)

// APIError 表示平台返回的非零业务码。
type APIError struct {
	// Code 平台错误码，见 docs/09-error-codes.md
	Code int
	// Msg 平台错误描述
	Msg string
	// StatusCode HTTP 状态码
	StatusCode int
	// Raw 原始响应报文，便于排查问题
	Raw string
}

// Error 实现 error 接口。
//
// 示例：
//
//	log.Println(err) // yunzhen: 接口返回错误 code=2609002 msg=第三方单据唯一标识已存在
func (e *APIError) Error() string {
	return fmt.Sprintf("yunzhen: 接口返回错误 code=%d msg=%s", e.Code, e.Msg)
}

// IsAPIError 判断 err 是否为平台业务错误。
//
// 示例：
//
//	if yunzhen.IsAPIError(err) {
//	    log.Println("业务错误码:", yunzhen.CodeOf(err))
//	}
func IsAPIError(err error) bool {
	var target *APIError
	return errors.As(err, &target)
}

// CodeOf 返回平台错误码，非业务错误返回 0。
//
// 示例：
//
//	switch yunzhen.CodeOf(err) {
//	case yunzhen.CodeOutIDExists:
//	    log.Println("单号重复")
//	}
func CodeOf(err error) int {
	var target *APIError
	if errors.As(err, &target) {
		return target.Code
	}
	return 0
}

// 本地错误。
var (
	ErrSignatureMismatch = errors.New("yunzhen: 回调验签失败")
	ErrEmptyEncryptData  = errors.New("yunzhen: 回调 encryptData 为空")
	ErrUnknownReturnType = errors.New("yunzhen: 未知的回调 returnType")
)
