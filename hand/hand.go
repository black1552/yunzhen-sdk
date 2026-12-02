// Package hand 实现 6.5 手诊 API。
//
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/apiapp/hand/home.html
package hand

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// 接口路径。
const (
	PathPrejudge = "/backend/interfacesvc/i/hand/task/pre"
	PathDetect   = "/backend/interfacesvc/i/hand/task/do"
)

// 回调 returnType 取值。
const (
	ReturnTypeResult     = 100
	ReturnTypeError      = 101
	ReturnTypePrejudgeOK = 110
	ReturnTypePrejudgeNG = 111
)

// Service 是手诊客户端。
type Service struct{ c *yunzhen.Client }

// New 创建手诊服务。
//
// 示例：
//
//	svc := hand.New(core)
func New(c *yunzhen.Client) *Service { return &Service{c: c} }

// PrejudgeRequest 手象预判入参。
type PrejudgeRequest struct {
	OutID            string
	Signature        string
	EncryptData      string
	ReturnURL        string
	ImageType        int
	LeftZhangImg     *yunzhen.UploadFile
	LeftMuzhiImg     *yunzhen.UploadFile
	LeftSizhiImg     *yunzhen.UploadFile
	RightZhangImg    *yunzhen.UploadFile
	RightMuzhiImg    *yunzhen.UploadFile
	RightSizhiImg    *yunzhen.UploadFile
	LeftZhangImgURL  string
	LeftMuzhiImgURL  string
	LeftSizhiImgURL  string
	RightZhangImgURL string
	RightMuzhiImgURL string
	RightSizhiImgURL string
}

// DetectRequest 确认提交入参。
type DetectRequest struct {
	OutID       string
	Signature   string
	EncryptData string
	Age         *int
	Sex         *int
}

// ComResult 是整体解读。
type ComResult struct {
	Risk string `json:"risk"`
}

// Result 是手诊结果。
type Result struct {
	ComResult *ComResult `json:"comResult"`
}

// ImageError 是单张图片的错误信息。
type ImageError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// CallbackError 按部位分组的手象错误。
type CallbackError struct {
	Main       *ImageError `json:"main"`
	ZhangLeft  *ImageError `json:"zhangLeft"`
	MuzhiLeft  *ImageError `json:"muzhiLeft"`
	SizhiLeft  *ImageError `json:"sizhiLeft"`
	ZhangRight *ImageError `json:"zhangRight"`
	MuzhiRight *ImageError `json:"muzhiRight"`
	SizhiRight *ImageError `json:"sizhiRight"`
}

// CallbackPayload 是回调报文。
type CallbackPayload struct {
	OutID      string         `json:"outId"`
	ReturnType int            `json:"returnType"`
	Result     *Result        `json:"result"`
	Error      *CallbackError `json:"error"`
}

// IsSuccess 判断是否最终结果。
//
// 示例：
//
//	if p.IsSuccess() { log.Println(p.Result.ComResult.Risk) }
func (p *CallbackPayload) IsSuccess() bool {
	return p != nil && p.ReturnType == ReturnTypeResult && p.Result != nil
}

// IsPrejudgeOK 判断预判是否合格。
//
// 示例：
//
//	if p.IsPrejudgeOK() { /* 可继续 Detect */ }
func (p *CallbackPayload) IsPrejudgeOK() bool {
	return p != nil && p.ReturnType == ReturnTypePrejudgeOK
}

// ErrorMessage 返回总体错误文本。
//
// 示例：
//
//	if p.ReturnType == hand.ReturnTypePrejudgeNG {
//	    log.Println("手象不合格:", p.ErrorMessage())
//	    log.Println("左手拇指:", p.Error.MuzhiLeft.Msg)
//	}
func (p *CallbackPayload) ErrorMessage() string {
	if p == nil || p.Error == nil || p.Error.Main == nil {
		return ""
	}
	return p.Error.Main.Msg
}

// Prejudge 手象预判（不计费）。
//
// 示例：
//
//	err := svc.Prejudge(ctx, hand.PrejudgeRequest{
//	    OutID: "1", ReturnURL: "https://your-domain.com/hand/cb",
//	    LeftZhangImg: left, RightZhangImg: right,
//	})
func (s *Service) Prejudge(ctx context.Context, req PrejudgeRequest) error {
	if req.OutID == "" || req.ReturnURL == "" {
		return errors.New("hand: Prejudge 需要 OutID 与 ReturnURL")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return err
	}
	encryptData := req.EncryptData
	files := map[string]*yunzhen.UploadFile{}
	if encryptData == "" {
		imageType := req.ImageType
		if imageType == 0 {
			if req.LeftZhangImg != nil {
				imageType = 1
			} else {
				imageType = 2
			}
		}
		payload := map[string]any{"returnUrl": req.ReturnURL, "imageType": imageType}
		if imageType == 2 {
			payload["leftZhangImgUrl"] = req.LeftZhangImgURL
			payload["leftMuzhiImgUrl"] = req.LeftMuzhiImgURL
			payload["leftSizhiImgUrl"] = req.LeftSizhiImgURL
			payload["rightZhangImgUrl"] = req.RightZhangImgURL
			payload["rightMuzhiImgUrl"] = req.RightMuzhiImgURL
			payload["rightSizhiImgUrl"] = req.RightSizhiImgURL
		} else {
			files["leftZhangImg"] = req.LeftZhangImg
			files["leftMuzhiImg"] = req.LeftMuzhiImg
			files["leftSizhiImg"] = req.LeftSizhiImg
			files["rightZhangImg"] = req.RightZhangImg
			files["rightMuzhiImg"] = req.RightMuzhiImg
			files["rightSizhiImg"] = req.RightSizhiImg
		}
		encryptData, err = yunzhen.EncryptJSON(s.c.Config().AESKey, payload)
		if err != nil {
			return err
		}
	}
	fields := map[string]string{"outId": req.OutID, "signature": signature, "encryptData": encryptData}
	return s.c.PostMultipart(ctx, PathPrejudge, fields, files, nil)
}

// Detect 确认提交手象检测（计费），返回预计秒数。
//
// 示例：
//
//	sec, err := svc.Detect(ctx, hand.DetectRequest{OutID: "1", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1)})
func (s *Service) Detect(ctx context.Context, req DetectRequest) (int, error) {
	if req.OutID == "" {
		return 0, errors.New("hand: Detect 需要 OutID")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return 0, err
	}
	encryptData := req.EncryptData
	if encryptData == "" {
		payload := map[string]any{}
		if req.Age != nil {
			payload["age"] = *req.Age
		}
		if req.Sex != nil {
			payload["sex"] = *req.Sex
		}
		encryptData, err = yunzhen.EncryptJSON(s.c.Config().AESKey, payload)
		if err != nil {
			return 0, err
		}
	}
	fields := map[string]string{"outId": req.OutID, "signature": signature, "encryptData": encryptData}
	var seconds int
	if err := s.c.PostMultipart(ctx, PathDetect, fields, nil, &seconds); err != nil {
		return 0, err
	}
	return seconds, nil
}

// ParseCallback 验签解密并解析回调。
//
// 示例：
//
//	cb, _ := yunzhen.CallbackFromRequest(r)
//	payload, err := svc.ParseCallback(cb)
//	if payload.IsSuccess() { log.Println(payload.Result.ComResult.Risk) }
func (s *Service) ParseCallback(cb yunzhen.Callback) (*CallbackPayload, error) {
	plain, err := s.c.ParseCallback(cb)
	if err != nil {
		return nil, err
	}
	var payload CallbackPayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return nil, fmt.Errorf("hand: 解析回调原文失败: %w", err)
	}
	return &payload, nil
}

// CallbackHandler 返回 HTTP 回调处理器。
//
// 示例：
//
//	http.Handle("/hand/callback", svc.CallbackHandler(handle))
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
