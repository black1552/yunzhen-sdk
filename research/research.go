// Package research 实现 10.x 中医AI辅助研究系统集成（舌诊/面诊结果回调）。
//
// 平台以表单提交 personCode、templateName、type、encryptData，密文用开通时分配的 AES 密钥解密。
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/ai-research/tongueCallback.html
package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// Callback 是平台提交的表单字段。
type Callback struct {
	PersonCode   string
	TemplateName string
	Type         string
	EncryptData  string
}

// TongueResult 是舌诊回调原文。
type TongueResult struct {
	PersonName        string `json:"personName"`
	PersonCode        string `json:"personCode"`
	PersonSex         string `json:"personSex"`
	PersonAge         string `json:"personAge"`
	PersonIDCardCode  string `json:"personIdCardCode"`
	PersonPhone       string `json:"personPhone"`
	DiagnosticResult  string `json:"diagnosticResult"`
	RandomCode        string `json:"randomCode"`
	ConstitutionNames string `json:"constitutionNames"`
	TreatPlan         string `json:"treatPlan"`
	IllProbability    string `json:"illProbability"`
	Feature           string `json:"feature"`
}

// FaceResult 是面诊回调原文。
type FaceResult struct {
	PersonName       string `json:"personName"`
	PersonCode       string `json:"personCode"`
	PersonSex        string `json:"personSex"`
	PersonAge        string `json:"personAge"`
	PersonIDCardCode string `json:"personIdCardCode"`
	PersonPhone      string `json:"personPhone"`
	DiagnosticResult string `json:"diagnosticResult"`
	RandomCode       string `json:"randomCode"`
	FaceFeature      string `json:"faceFeature"`
	Result           string `json:"result"`
}

// Service 是研究系统回调客户端。
type Service struct{ c *yunzhen.Client }

// New 创建研究系统回调服务。
//
// 示例：
//
//	svc := research.New(core)
func New(c *yunzhen.Client) *Service { return &Service{c: c} }

// CallbackFromRequest 提取表单字段。
//
// 示例：
//
//	cb, err := research.CallbackFromRequest(r)
func CallbackFromRequest(r *http.Request) (Callback, error) {
	if r == nil {
		return Callback{}, errors.New("research: 请求为空")
	}
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		if err2 := r.ParseForm(); err2 != nil {
			return Callback{}, fmt.Errorf("research: 解析表单失败: %w", err2)
		}
	}
	cb := Callback{
		PersonCode:   strings.TrimSpace(r.FormValue("personCode")),
		TemplateName: strings.TrimSpace(r.FormValue("templateName")),
		Type:         strings.TrimSpace(r.FormValue("type")),
		EncryptData:  strings.ReplaceAll(strings.TrimSpace(r.FormValue("encryptData")), " ", "+"),
	}
	if cb.EncryptData == "" {
		return cb, yunzhen.ErrEmptyEncryptData
	}
	return cb, nil
}

// ParseTongue 解密并解析舌诊回调。
//
// 示例：
//
//	cb, _ := research.CallbackFromRequest(r)
//	res, err := svc.ParseTongue(cb)
//	log.Println(res.ConstitutionNames)
func (s *Service) ParseTongue(cb Callback) (*TongueResult, error) {
	plain, err := yunzhen.AESDecrypt(cb.EncryptData, s.c.Config().AESKey)
	if err != nil {
		return nil, err
	}
	var res TongueResult
	if err := json.Unmarshal([]byte(plain), &res); err != nil {
		return nil, fmt.Errorf("research: 解析舌诊回调失败: %w", err)
	}
	return &res, nil
}

// ParseFace 解密并解析面诊回调。
//
// 示例：
//
//	res, err := svc.ParseFace(cb)
//	log.Println(res.FaceFeature)
func (s *Service) ParseFace(cb Callback) (*FaceResult, error) {
	plain, err := yunzhen.AESDecrypt(cb.EncryptData, s.c.Config().AESKey)
	if err != nil {
		return nil, err
	}
	var res FaceResult
	if err := json.Unmarshal([]byte(plain), &res); err != nil {
		return nil, fmt.Errorf("research: 解析面诊回调失败: %w", err)
	}
	return &res, nil
}

// TongueHandler 返回舌诊回调处理器。
//
// 示例：
//
//	http.Handle("/research/tongue", svc.TongueHandler(func(ctx context.Context, r *research.TongueResult) error {
//	    return nil
//	}))
func (s *Service) TongueHandler(fn func(ctx context.Context, res *TongueResult) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cb, err := CallbackFromRequest(r)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		res, err := s.ParseTongue(cb)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		if fn != nil {
			if err := fn(r.Context(), res); err != nil {
				http.Error(w, "error: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		yunzhen.WriteCallbackSuccess(w)
	}
}

// FaceHandler 返回面诊回调处理器。
//
// 示例：
//
//	http.Handle("/research/face", svc.FaceHandler(handle))
func (s *Service) FaceHandler(fn func(ctx context.Context, res *FaceResult) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cb, err := CallbackFromRequest(r)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		res, err := s.ParseFace(cb)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		if fn != nil {
			if err := fn(r.Context(), res); err != nil {
				http.Error(w, "error: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		yunzhen.WriteCallbackSuccess(w)
	}
}
