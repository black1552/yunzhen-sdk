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
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string
	// Signature 对 OutID 的 RSA(MD5withRSA) 签名，留空由 SDK 用开发者私钥自动生成
	Signature string
	// ImageType 图片类型：1=文件对象，2=网络图片地址
	ImageType int
	// Images 舌面图片文件（ImageType=1 时必传）
	Images *yunzhen.UploadFile
	// BackImages 舌下图片文件（ImageType=1 时可选）
	BackImages *yunzhen.UploadFile
	// ImageURL 舌面图片地址（ImageType=2 时必传）
	ImageURL string
	// BackImageURL 舌下图片地址（ImageType=2 时可选）
	BackImageURL string
	// ReturnURL 结果回调地址，需公网可访问（http/https）
	ReturnURL string
}

// DiagnoseRequest 舌诊提交入参。
type DiagnoseRequest struct {
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string
	// Signature 对 OutID 的 RSA(MD5withRSA) 签名，留空由 SDK 用开发者私钥自动生成
	Signature string
	// EncryptData AES(ECB/PKCS5) 加密后的数据，留空由 SDK 按下方字段自动生成
	EncryptData string
	// Age 年龄，取值 ≥ 0，可选
	Age *int
	// Sex 性别：0=未知，1=男，2=女
	Sex *int
	// DiseaseCode 检测类别编码，默认 C00.D00（体质与健康状态）
	DiseaseCode string
}

// Answer 是一条问诊回答。
type Answer struct {
	// QuestionIndex 问诊问题序号，来自回调下发的问题
	QuestionIndex int `json:"questionIndex"`
	// AnswerCode 选中的选项文本，取自该问题的 answerOptions
	AnswerCode string `json:"answerCode,omitempty"`
	// SubAnswers 选中的子选项，取自 subAnswerOptions（与 answerCode 二选一）
	SubAnswers string `json:"subAnswers,omitempty"`
}

// InquiryRequest 问诊回答入参。
type InquiryRequest struct {
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string
	// Signature 对 OutID 的 RSA(MD5withRSA) 签名，留空由 SDK 用开发者私钥自动生成
	Signature string
	// EncryptData AES(ECB/PKCS5) 加密后的数据，留空由 SDK 按下方字段自动生成
	EncryptData string
	// Answers 问诊回答列表
	Answers []Answer
}

// Question 是回调下发的问诊问题。
type Question struct {
	// QuestionIndex 问诊问题序号，来自回调下发的问题
	QuestionIndex int `json:"questionIndex"`
	// QuestionContent 问题内容
	QuestionContent string `json:"questionContent"`
	// AnswerOptions 问题选项，多个以逗号分隔（单选）
	AnswerOptions string `json:"answerOptions"`
	// DefaultOption 默认选项，用户未作答时使用
	DefaultOption string `json:"defaultOption"`
	// MainPerformance 主要表现，辅助字段，可不展示
	MainPerformance string `json:"mainPerformance"`
}

// Result 是最终辨识结果。
type Result struct {
	// ConstitutionCodes 体质编码，多个以逗号分隔（见枚举 08-enums.md）
	ConstitutionCodes string `json:"constitutionCodes"`
	// ConstitutionNames 体质名称，兼夹体质如「气虚痰湿」
	ConstitutionNames string `json:"constitutionNames"`
	// ConstitutionCurveSort 体质曲线排序，用于雷达图/曲线图排序
	ConstitutionCurveSort int `json:"constitutionCurveSort"`
	// ConstitutionDescribe 体质描述文本
	ConstitutionDescribe string `json:"constitutionDescribe"`
	// SymptomName 证型，对体质的进一步细化
	SymptomName string `json:"symptomName"`
	// SingleConfig 单一体质编码，逗号分隔（构成兼夹体质的单一编码）
	SingleConfig string `json:"singleConfig"`
	// SingleConfigName 单一体质名称，逗号分隔
	SingleConfigName string `json:"singleConfigName"`
	// TreatPlanJSON 健康指导方案 JSON 字符串，用 Result.TreatPlan() 解析
	TreatPlanJSON string `json:"treatPlanJson"`
	// Feature 舌象特征分析（舌色、舌质、舌苔等）
	Feature string `json:"feature"`
	// IllProbability 24 节气患病率
	IllProbability *yunzhen.IllProbability `json:"illProbability"`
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
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string `json:"outId"`
	// ReturnType 回调类型：31/32 预判、0 问诊、1 结果、2 错误
	ReturnType int `json:"returnType"`
	// Result 辨识结果，returnType=1 时有值
	Result *Result `json:"result"`
	// Error 错误信息，失败时有值
	Error *yunzhen.CallbackError `json:"error"`
	// InquiryQuestions 问诊问题列表，returnType=0 时有值
	InquiryQuestions []Question `json:"inquiryQuestions"`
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

// Prejudge 舌象预判。
//
// 计费：不计费。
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

// Diagnose 提交舌诊检测，返回预计秒数。
//
// 计费：成功即计费。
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
// 计费：不单独计费（费用在 Diagnose 提交检测时产生）。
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
// 计费：回调解析，不计费。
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
// 计费：回调处理，不计费。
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
