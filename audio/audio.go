// Package audio 实现 6.4 闻诊 API（咳声 + 朗读声）。
//
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/apiapp/audio/home.html
package audio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// PathTask 是闻诊提交接口。
const PathTask = "/backend/interfacesvc/i/audio/task"

// 回调 returnType 取值。
const (
	ReturnTypeResult = 100
	ReturnTypeError  = 101
)

// Service 是闻诊客户端。
type Service struct{ c *yunzhen.Client }

// New 创建闻诊服务。
//
// 示例：
//
//	svc := audio.New(core)
func New(c *yunzhen.Client) *Service { return &Service{c: c} }

// TaskRequest 是闻诊提交入参。
type TaskRequest struct {
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string
	// Signature 对 OutID 的 RSA(MD5withRSA) 签名，留空由 SDK 用开发者私钥自动生成
	Signature string
	// EncryptData AES(ECB/PKCS5) 加密后的数据，留空由 SDK 按下方字段自动生成
	EncryptData string
	// ReturnURL 结果回调地址，需公网可访问（http/https）
	ReturnURL string
	// Age 年龄，取值 ≥ 0，可选
	Age *int
	// Sex 性别：0=未知，1=男，2=女
	Sex *int
	// FileType 音频文件类型：1=文件对象，2=网络地址
	FileType int
	// KesouURL 咳声文件地址（FileType=2 时必传）
	KesouURL string
	// Langdu1URL 朗读声1地址（FileType=2 时必传）
	Langdu1URL string
	// Langdu2URL 朗读声2地址（FileType=2 时必传）
	Langdu2URL string
	// Language 国际化：空=简体，traditional=繁体，en=英文
	Language string
	// Kesou 咳声音频文件（FileType=1 时必传）
	Kesou *yunzhen.UploadFile
	// Langdu1 朗读声1音频文件（FileType=1 时必传）
	Langdu1 *yunzhen.UploadFile
	// Langdu2 朗读声2音频文件（FileType=1 时必传）
	Langdu2 *yunzhen.UploadFile
}

// Feature 是声音特征。
type Feature struct {
	// Code 特征编码
	Code string `json:"code"`
	// Name 特征名称
	Name string `json:"name"`
	// Description 特征描述
	Description string `json:"description"`
	// SimpleDescription 特征简述
	SimpleDescription string `json:"simpleDescription"`
}

// Result 是闻诊结果。
type Result struct {
	// Kesheng 咳声特征列表
	Kesheng []Feature `json:"kesheng"`
	// Yusheng 朗读声特征列表
	Yusheng []Feature `json:"yusheng"`
}

// CallbackPayload 是回调报文。
type CallbackPayload struct {
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string `json:"outId"`
	// ReturnType 回调类型：100 最终结果 / 101 错误
	ReturnType int `json:"returnType"`
	// Result 闻诊结果，returnType=100 时有值
	Result *Result `json:"result"`
	// Error 错误信息，returnType=101 时有值
	Error *yunzhen.CallbackError `json:"error"`
}

// IsSuccess 判断是否最终结果。
//
// 示例：
//
//	if p.IsSuccess() { log.Println(len(p.Result.Kesheng)) }
func (p *CallbackPayload) IsSuccess() bool {
	return p != nil && p.ReturnType == ReturnTypeResult && p.Result != nil
}

// ErrorMessage 返回错误文本。
//
// 示例：
//
//	if p.ReturnType == audio.ReturnTypeError { log.Println(p.ErrorMessage()) }
func (p *CallbackPayload) ErrorMessage() string {
	if p == nil || p.Error == nil {
		return ""
	}
	return p.Error.Msg
}

// Task 提交闻诊检测，返回预计秒数。
//
// 计费：成功即计费。
//
// 示例：
//
//	kesou, _ := yunzhen.FileFromPath("./kesou.wav")
//	langdu1, _ := yunzhen.FileFromPath("./langdu1.wav")
//	langdu2, _ := yunzhen.FileFromPath("./langdu2.wav")
//	sec, err := svc.Task(ctx, audio.TaskRequest{
//	    OutID: "1", ReturnURL: "https://your-domain.com/audio/cb",
//	    Kesou: kesou, Langdu1: langdu1, Langdu2: langdu2,
//	})
func (s *Service) Task(ctx context.Context, req TaskRequest) (int, error) {
	if req.OutID == "" || req.ReturnURL == "" {
		return 0, errors.New("audio: Task 需要 OutID 与 ReturnURL")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return 0, err
	}
	encryptData := req.EncryptData
	files := map[string]*yunzhen.UploadFile{}
	if encryptData == "" {
		fileType := req.FileType
		if fileType == 0 {
			if req.Kesou != nil {
				fileType = 1
			} else {
				fileType = 2
			}
		}
		payload := map[string]any{"returnUrl": req.ReturnURL, "fileType": fileType}
		if req.Age != nil {
			payload["age"] = *req.Age
		}
		if req.Sex != nil {
			payload["sex"] = *req.Sex
		}
		if req.Language != "" {
			payload["language"] = req.Language
		}
		if fileType == 2 {
			payload["kesouUrl"] = req.KesouURL
			payload["langdu1Url"] = req.Langdu1URL
			payload["langdu2Url"] = req.Langdu2URL
		} else {
			files["kesou"] = req.Kesou
			files["langdu1"] = req.Langdu1
			files["langdu2"] = req.Langdu2
		}
		encryptData, err = yunzhen.EncryptJSON(s.c.Config().AESKey, payload)
		if err != nil {
			return 0, err
		}
	}
	fields := map[string]string{"outId": req.OutID, "signature": signature, "encryptData": encryptData}
	var seconds int
	if err := s.c.PostMultipart(ctx, PathTask, fields, files, &seconds); err != nil {
		return 0, err
	}
	return seconds, nil
}

// ParseCallback 验签解密并解析回调。
//
// 计费：回调解析，不计费。
//
// 示例：
//
//	cb, _ := yunzhen.CallbackFromRequest(r)
//	payload, err := svc.ParseCallback(cb)
//	if payload.IsSuccess() {
//	    for _, f := range payload.Result.Kesheng { log.Println(f.Name) }
//	}
func (s *Service) ParseCallback(cb yunzhen.Callback) (*CallbackPayload, error) {
	plain, err := s.c.ParseCallback(cb)
	if err != nil {
		return nil, err
	}
	var payload CallbackPayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return nil, fmt.Errorf("audio: 解析回调原文失败: %w", err)
	}
	return &payload, nil
}

// CallbackHandler 返回 HTTP 回调处理器。
//
// 计费：回调处理，不计费。
//
// 示例：
//
//	http.Handle("/audio/callback", svc.CallbackHandler(handle))
func (s *Service) CallbackHandler(fn func(ctx context.Context, p *CallbackPayload) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cb, err := yunzhen.CallbackFromRequest(r)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		payload, err := s.ParseCallback(cb)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		if fn != nil {
			if err := fn(r.Context(), payload); err != nil {
				http.Error(w, "error: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		yunzhen.WriteCallbackSuccess(w)
	}
}
