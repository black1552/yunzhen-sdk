// Package composite 实现 6.3 中医辨识 v2 API（舌面象 + 问诊）。
//
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/apiapp/composite/home.html
package composite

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
	PathPrejudge = "/backend/interfacesvc/i/composite/task/pre"
	PathConfirm  = "/backend/interfacesvc/i/composite/task/do"
	PathInquiry  = "/backend/interfacesvc/i/composite/task/inquiryAnswer"
)

// 回调 returnType 取值。
const (
	ReturnTypeInquiry    = 0
	ReturnTypeResult     = 1
	ReturnTypeError      = 2
	ReturnTypePrejudgeOK = 31
	ReturnTypePrejudgeNG = 32
)

// 预判严格程度。
const (
	StrictNormal2Img = 0
	StrictNormal3Img = 5
	StrictStrict3Img = 10
	StrictStrict5Img = 100
)

// Service 是中医辨识 v2 客户端。
type Service struct{ c *yunzhen.Client }

// New 创建中医辨识 v2 服务。
//
// 示例：
//
//	svc := composite.New(core)
func New(c *yunzhen.Client) *Service { return &Service{c: c} }

// PrejudgeRequest 舌面象预判入参。
type PrejudgeRequest struct {
	OutID            string
	Signature        string
	ReturnURL        string
	ImageType        int
	TongueImg        *yunzhen.UploadFile
	TongueBackImg    *yunzhen.UploadFile
	FaceImg          *yunzhen.UploadFile
	FaceLeftImg      *yunzhen.UploadFile
	FaceRightImg     *yunzhen.UploadFile
	TongueImgURL     string
	TongueBackImgURL string
	FaceImgURL       string
	FaceLeftImgURL   string
	FaceRightImgURL  string
	StrictLevel      int
}

// ConfirmRequest 确认提交入参。
type ConfirmRequest struct {
	OutID          string
	Signature      string
	EncryptData    string
	UserName       string
	Age            *int
	Sex            *int
	Height         *float64
	Weight         *float64
	DiseaseCode    string
	RequireInquiry *bool
	Language       string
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
	QuestionIndex    int    `json:"questionIndex"`
	QuestionContent  string `json:"questionContent"`
	MainPerformance  string `json:"mainPerformance"`
	AnswerOptions    string `json:"answerOptions"`
	DefaultOption    string `json:"defaultOption"`
	SubAnswerOptions string `json:"subAnswerOptions"`
}

// DiseaseRisk 是疾病风险评估项。
type DiseaseRisk struct {
	ID             int     `json:"id"`
	DiseaseName    string  `json:"diseaseName"`
	DiseaseImg     string  `json:"diseaseImg"`
	DiseaseIntro   string  `json:"diseaseIntro"`
	Explain        string  `json:"explain"`
	RiskIndex      float64 `json:"riskIndex"`
	RiskLevel      string  `json:"riskLevel"`
	RiskName       string  `json:"riskName"`
	ReferenceScore float64 `json:"referenceScore"`
	Tip            string  `json:"tip"`
}

// Result 是最终结果。
type Result struct {
	ConstitutionCodes     string                  `json:"constitutionCodes"`
	ConstitutionNames     string                  `json:"constitutionNames"`
	ConstitutionCurveSort int                     `json:"constitutionCurveSort"`
	ConstitutionDescribe  string                  `json:"constitutionDescribe"`
	SymptomName           string                  `json:"symptomName"`
	TreatPlanJSON         string                  `json:"treatPlanJson"`
	HealthIndex           float64                 `json:"healthIndex"`
	DiseaseRisks          []DiseaseRisk           `json:"diseaseRisks"`
	IllProbability        *yunzhen.IllProbability `json:"illProbability"`
	CharacterMap          map[string]any          `json:"characterMap"`
	BMIEvaluation         map[string]any          `json:"bmiEvaluation"`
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
	InquiryRound     int                    `json:"inquiryRound"`
}

// IsSuccess 判断是否最终结果。
//
// 示例：
//
//	if p.IsSuccess() { log.Println(p.Result.HealthIndex) }
func (p *CallbackPayload) IsSuccess() bool {
	return p != nil && p.ReturnType == ReturnTypeResult && p.Result != nil
}

// NeedsInquiry 判断是否下发问诊问题。
//
// 示例：
//
//	if p.NeedsInquiry() { log.Println(p.InquiryRound) }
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

// Prejudge 舌面象预判（不计费）。
//
// 示例：
//
//	err := svc.Prejudge(ctx, composite.PrejudgeRequest{
//	    OutID: "1", ReturnURL: "https://your-domain.com/cb",
//	    TongueImg: tongue, FaceImg: face,
//	})
func (s *Service) Prejudge(ctx context.Context, req PrejudgeRequest) error {
	if req.OutID == "" || req.ReturnURL == "" {
		return errors.New("composite: Prejudge 需要 OutID 与 ReturnURL")
	}
	imageType := req.ImageType
	if imageType == 0 {
		if req.TongueImg != nil {
			imageType = 1
		} else {
			imageType = 2
		}
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return err
	}
	payload := map[string]any{"returnUrl": req.ReturnURL, "imageType": imageType}
	if req.StrictLevel != 0 {
		payload["strictLevel"] = req.StrictLevel
	}
	files := map[string]*yunzhen.UploadFile{}
	if imageType == 1 {
		if req.TongueImg == nil || req.FaceImg == nil {
			return errors.New("composite: ImageType=1 时 TongueImg 与 FaceImg 必传")
		}
		files["tongueImg"] = req.TongueImg
		files["tongueBackImg"] = req.TongueBackImg
		files["faceImg"] = req.FaceImg
		files["faceLeftImg"] = req.FaceLeftImg
		files["faceRightImg"] = req.FaceRightImg
	} else {
		payload["tongueImgUrl"] = req.TongueImgURL
		payload["tongueBackImgUrl"] = req.TongueBackImgURL
		payload["faceImgUrl"] = req.FaceImgURL
		payload["faceLeftImgUrl"] = req.FaceLeftImgURL
		payload["faceRightImgUrl"] = req.FaceRightImgURL
	}
	encryptData, err := yunzhen.EncryptJSON(s.c.Config().AESKey, payload)
	if err != nil {
		return err
	}
	fields := map[string]string{"outId": req.OutID, "signature": signature, "encryptData": encryptData}
	return s.c.PostMultipart(ctx, PathPrejudge, fields, files, nil)
}

// Confirm 确认提交舌面象检测（计费），返回预计秒数。
//
// 示例：
//
//	sec, err := svc.Confirm(ctx, composite.ConfirmRequest{
//	    OutID: "1", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1),
//	    Height: &h, Weight: &w, RequireInquiry: &yes,
//	})
func (s *Service) Confirm(ctx context.Context, req ConfirmRequest) (int, error) {
	if req.OutID == "" {
		return 0, errors.New("composite: Confirm 需要 OutID")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return 0, err
	}
	encryptData := req.EncryptData
	if encryptData == "" {
		payload := map[string]any{}
		if req.UserName != "" {
			payload["userName"] = req.UserName
		}
		if req.Age != nil {
			payload["age"] = *req.Age
		}
		if req.Sex != nil {
			payload["sex"] = *req.Sex
		}
		if req.Height != nil {
			payload["height"] = *req.Height
		}
		if req.Weight != nil {
			payload["weight"] = *req.Weight
		}
		if req.DiseaseCode != "" {
			payload["diseaseCode"] = req.DiseaseCode
		}
		if req.RequireInquiry != nil {
			payload["requireInquiry"] = *req.RequireInquiry
		}
		if req.Language != "" {
			payload["language"] = req.Language
		}
		encryptData, err = yunzhen.EncryptJSON(s.c.Config().AESKey, payload)
		if err != nil {
			return 0, err
		}
	}
	fields := map[string]string{"outId": req.OutID, "signature": signature, "encryptData": encryptData}
	var seconds int
	if err := s.c.PostMultipart(ctx, PathConfirm, fields, nil, &seconds); err != nil {
		return 0, err
	}
	return seconds, nil
}

// Inquiry 提交问诊回答，返回预计秒数。
//
// 示例：
//
//	sec, err := svc.Inquiry(ctx, composite.InquiryRequest{
//	    OutID: "1",
//	    Answers: []composite.Answer{{QuestionIndex: 1, AnswerCode: "是"}},
//	})
func (s *Service) Inquiry(ctx context.Context, req InquiryRequest) (int, error) {
	if req.OutID == "" {
		return 0, errors.New("composite: Inquiry 需要 OutID")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return 0, err
	}
	encryptData := req.EncryptData
	if encryptData == "" {
		if len(req.Answers) == 0 {
			return 0, errors.New("composite: Inquiry 需要 Answers 或 EncryptData")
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
func (s *Service) ParseCallback(cb yunzhen.Callback) (*CallbackPayload, error) {
	plain, err := s.c.ParseCallback(cb)
	if err != nil {
		return nil, err
	}
	var payload CallbackPayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return nil, fmt.Errorf("composite: 解析回调原文失败: %w", err)
	}
	return &payload, nil
}

// CallbackHandler 返回 HTTP 回调处理器。
//
// 示例：
//
//	http.Handle("/composite/callback", svc.CallbackHandler(handle))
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
