// Package health 实现 6.2 中医辨识 v1 API（舌象 + 问诊 + 证型）。
//
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/apiapp/health/home.html
package health

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// 接口路径。
const (
	PathPrejudge = "/backend/interfacesvc/i/tongue/secret/task/pre"
	PathDiagnose = "/backend/interfacesvc/i/tongue/secret/task/do"
	PathInquiry  = "/backend/interfacesvc/i/tongue/secret/task/inquiryAnswer"
)

// 回调 returnType 取值。
const (
	ReturnTypeInquiry    = 0
	ReturnTypeResult     = 1
	ReturnTypeError      = 2
	ReturnTypePrejudgeOK = 31
	ReturnTypePrejudgeNG = 32
)

// Service 是中医辨识 v1 客户端。
type Service struct{ c *yunzhen.Client }

// New 创建中医辨识 v1 服务。
//
// 示例：
//
//	svc := health.New(core)
func New(c *yunzhen.Client) *Service { return &Service{c: c} }

// PrejudgeRequest 舌象预判入参。
type PrejudgeRequest struct {
	OutID        string
	Signature    string
	ImageType    int
	Images       *yunzhen.UploadFile
	BackImages   *yunzhen.UploadFile
	ImageURL     string
	BackImageURL string
	ReturnURL    string
}

// DiagnoseRequest 舌诊提交入参。
type DiagnoseRequest struct {
	OutID       string
	Signature   string
	EncryptData string
	Age         *int
	Sex         *int
	DiseaseCode string
}

// Answer 是一条问诊回答。
type Answer struct {
	QuestionIndex int    `json:"questionIndex"`
	AnswerCode    string `json:"answerCode,omitempty"`
	SubAnswers    string `json:"subAnswers,omitempty"`
}

// InquiryRequest 问诊回答入参。
type InquiryRequest struct {
	OutID       string
	Signature   string
	EncryptData string
	Answers     []Answer
}

// Question 是回调下发的问诊问题。
type Question struct {
	QuestionIndex   int    `json:"questionIndex"`
	QuestionContent string `json:"questionContent"`
	AnswerOptions   string `json:"answerOptions"`
	DefaultOption   string `json:"defaultOption"`
	MainPerformance string `json:"mainPerformance"`
}

// Result 是最终辨识结果。
type Result struct {
	ConstitutionCodes     string                  `json:"constitutionCodes"`
	ConstitutionNames     string                  `json:"constitutionNames"`
	ConstitutionCurveSort int                     `json:"constitutionCurveSort"`
	ConstitutionDescribe  string                  `json:"constitutionDescribe"`
	SymptomName           string                  `json:"symptomName"`
	SingleConfig          string                  `json:"singleConfig"`
	SingleConfigName      string                  `json:"singleConfigName"`
	TreatPlanJSON         string                  `json:"treatPlanJson"`
	Feature               string                  `json:"feature"`
	IllProbability        *yunzhen.IllProbability `json:"illProbability"`
}

// TreatPlan 解析健康指导方案。
//
// 示例：
//
//	plan, _ := payload.Result.TreatPlan()
func (r *Result) TreatPlan() (*yunzhen.TreatPlan, error) {
	if r == nil {
		return &yunzhen.TreatPlan{}, nil
	}
	return yunzhen.ParseTreatPlan(r.TreatPlanJSON)
}

// CallbackPayload 是回调报文。
type CallbackPayload struct {
	OutID            string                 `json:"outId"`
	ReturnType       int                    `json:"returnType"`
	Result           *Result                `json:"result"`
	Error            *yunzhen.CallbackError `json:"error"`
	InquiryQuestions []Question             `json:"inquiryQuestions"`
}

// IsSuccess 判断是否最终结果。
//
// 示例：
//
//	if p.IsSuccess() { log.Println(p.Result.SymptomName) }
func (p *CallbackPayload) IsSuccess() bool {
	return p != nil && p.ReturnType == ReturnTypeResult && p.Result != nil
}

// NeedsInquiry 判断是否需要展示问诊问题。
//
// 示例：
//
//	if p.NeedsInquiry() {
//	    for _, q := range p.InquiryQuestions { log.Println(q.QuestionContent) }
//	}
func (p *CallbackPayload) NeedsInquiry() bool { return p != nil && p.ReturnType == ReturnTypeInquiry }

// ErrorMessage 返回错误文本。
//
// 示例：
//
//	log.Println(p.ErrorMessage())
func (p *CallbackPayload) ErrorMessage() string {
	if p == nil || p.Error == nil {
		return ""
	}
	return p.Error.Msg
}

// Prejudge 舌象预判（不计费）。
//
// 示例：
//
//	err := svc.Prejudge(ctx, health.PrejudgeRequest{OutID: "1", Images: img, ReturnURL: url})
func (s *Service) Prejudge(ctx context.Context, req PrejudgeRequest) error {
	if req.OutID == "" || req.ReturnURL == "" {
		return errors.New("health: Prejudge 需要 OutID 与 ReturnURL")
	}
	imageType := req.ImageType
	if imageType == 0 {
		if req.Images != nil {
			imageType = 1
		} else {
			imageType = 2
		}
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return err
	}
	fields := map[string]string{
		"outId":     req.OutID,
		"signature": signature,
		"returnUrl": req.ReturnURL,
		"imageType": strconv.Itoa(imageType),
	}
	files := map[string]*yunzhen.UploadFile{}
	if imageType == 1 {
		if req.Images == nil {
			return errors.New("health: ImageType=1 时 Images 必传")
		}
		files["images"] = req.Images
		files["backImages"] = req.BackImages
	} else {
		fields["imageUrl"] = req.ImageURL
		fields["backImageUrl"] = req.BackImageURL
	}
	return s.c.PostMultipart(ctx, PathPrejudge, fields, files, nil)
}

// Diagnose 提交舌诊检测（计费），返回预计秒数。
//
// 示例：
//
//	sec, err := svc.Diagnose(ctx, health.DiagnoseRequest{OutID: "1", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1)})
func (s *Service) Diagnose(ctx context.Context, req DiagnoseRequest) (int, error) {
	if req.OutID == "" {
		return 0, errors.New("health: Diagnose 需要 OutID")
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
		if req.DiseaseCode != "" {
			payload["diseaseCode"] = req.DiseaseCode
		}
		encryptData, err = yunzhen.EncryptJSON(s.c.Config().AESKey, payload)
		if err != nil {
			return 0, err
		}
	}
	fields := map[string]string{"outId": req.OutID, "signature": signature, "encryptData": encryptData}
	var seconds int
	if err := s.c.PostMultipart(ctx, PathDiagnose, fields, nil, &seconds); err != nil {
		return 0, err
	}
	return seconds, nil
}

// Inquiry 提交问诊回答，返回预计秒数。
//
// 示例：
//
//	sec, err := svc.Inquiry(ctx, health.InquiryRequest{
//	    OutID:   "1",
//	    Answers: []health.Answer{{QuestionIndex: 1, AnswerCode: "是"}},
//	})
func (s *Service) Inquiry(ctx context.Context, req InquiryRequest) (int, error) {
	if req.OutID == "" {
		return 0, errors.New("health: Inquiry 需要 OutID")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return 0, err
	}
	encryptData := req.EncryptData
	if encryptData == "" {
		if len(req.Answers) == 0 {
			return 0, errors.New("health: Inquiry 需要 Answers 或 EncryptData")
		}
		encryptData, err = yunzhen.EncryptJSON(s.c.Config().AESKey, map[string]any{
			"outId": req.OutID, "inquiryAnswers": req.Answers,
		})
		if err != nil {
			return 0, err
		}
	}
	fields := map[string]string{"outId": req.OutID, "signature": signature, "encryptData": encryptData}
	var seconds int
	if err := s.c.PostMultipart(ctx, PathInquiry, fields, nil, &seconds); err != nil {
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
//	if payload.NeedsInquiry() {
//	    for _, q := range payload.InquiryQuestions { log.Println(q.QuestionContent) }
//	}
func (s *Service) ParseCallback(cb yunzhen.Callback) (*CallbackPayload, error) {
	plain, err := s.c.ParseCallback(cb)
	if err != nil {
		return nil, err
	}
	var payload CallbackPayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return nil, fmt.Errorf("health: 解析回调原文失败: %w", err)
	}
	return &payload, nil
}

// CallbackHandler 返回 HTTP 回调处理器。
//
// 示例：
//
//	http.Handle("/health/callback", svc.CallbackHandler(func(ctx context.Context, p *health.CallbackPayload) error {
//	    return nil
//	}))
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
