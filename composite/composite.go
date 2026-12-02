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
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string
	// Signature 对 OutID 的 RSA(MD5withRSA) 签名，留空由 SDK 用开发者私钥自动生成
	Signature string
	// ReturnURL 结果回调地址，需公网可访问（http/https）
	ReturnURL string
	// ImageType 图片类型：1=文件对象，2=网络图片地址
	ImageType int
	// TongueImg 舌面图片文件（ImageType=1 时必传）
	TongueImg *yunzhen.UploadFile
	// TongueBackImg 舌下图片文件（ImageType=1 时可选）
	TongueBackImg *yunzhen.UploadFile
	// FaceImg 正面图片文件（ImageType=1 时必传）
	FaceImg *yunzhen.UploadFile
	// FaceLeftImg 左侧面图片文件（ImageType=1 时可选）
	FaceLeftImg *yunzhen.UploadFile
	// FaceRightImg 右侧面图片文件（ImageType=1 时可选）
	FaceRightImg *yunzhen.UploadFile
	// TongueImgURL 舌面图片地址（ImageType=2 时必传）
	TongueImgURL string
	// TongueBackImgURL 舌下图片地址（ImageType=2 时可选）
	TongueBackImgURL string
	// FaceImgURL 正面图片地址（ImageType=2 时必传）
	FaceImgURL string
	// FaceLeftImgURL 左侧面图片地址（ImageType=2 时可选）
	FaceLeftImgURL string
	// FaceRightImgURL 右侧面图片地址（ImageType=2 时可选）
	FaceRightImgURL string
	// StrictLevel 预判严格程度：0/5/10/100，默认 0
	StrictLevel int
}

// ConfirmRequest 确认提交入参。
type ConfirmRequest struct {
	// OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
	OutID string
	// Signature 对 OutID 的 RSA(MD5withRSA) 签名，留空由 SDK 用开发者私钥自动生成
	Signature string
	// EncryptData AES(ECB/PKCS5) 加密后的数据，留空由 SDK 按下方字段自动生成
	EncryptData string
	// UserName 姓名，可选
	UserName string
	// Age 年龄，取值 ≥ 0，可选
	Age *int
	// Sex 性别：0=未知，1=男，2=女
	Sex *int
	// Height 身高，单位 cm，可选
	Height *float64
	// Weight 体重，单位 kg，可选
	Weight *float64
	// DiseaseCode 检测类别编码，默认 C00.D00（体质与健康状态）
	DiseaseCode string
	// RequireInquiry 是否需要问诊环节，true 时回调可能下发问诊问题
	RequireInquiry *bool
	// Language 国际化：空=简体，traditional=繁体，en=英文
	Language string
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
	// MainPerformance 主要表现，辅助字段
	MainPerformance string `json:"mainPerformance"`
	// AnswerOptions 问题选项，多个逗号分隔
	AnswerOptions string `json:"answerOptions"`
	// DefaultOption 默认选项，用户未作答时使用
	DefaultOption string `json:"defaultOption"`
	// SubAnswerOptions 问题子选项，存在时可替代 answerOptions
	SubAnswerOptions string `json:"subAnswerOptions"`
}

// DiseaseRisk 是疾病风险评估项。
type DiseaseRisk struct {
	// ID 风险项 ID
	ID int `json:"id"`
	// DiseaseName 疾病/评估名称
	DiseaseName string `json:"diseaseName"`
	// DiseaseImg 疾病示意图地址
	DiseaseImg string `json:"diseaseImg"`
	// DiseaseIntro 疾病简介
	DiseaseIntro string `json:"diseaseIntro"`
	// Explain 本次评估说明
	Explain string `json:"explain"`
	// RiskIndex 风险指数
	RiskIndex float64 `json:"riskIndex"`
	// RiskLevel 风险等级，如「低风险」
	RiskLevel string `json:"riskLevel"`
	// RiskName 风险名称，如「轻度风险」
	RiskName string `json:"riskName"`
	// ReferenceScore 参考分值
	ReferenceScore float64 `json:"referenceScore"`
	// Tip 改善建议
	Tip string `json:"tip"`
}

// Result 是最终结果。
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
	// TreatPlanJSON 健康指导方案 JSON 字符串，用 Result.TreatPlan() 解析
	TreatPlanJSON string `json:"treatPlanJson"`
	// HealthIndex 健康指数，越大越健康
	HealthIndex float64 `json:"healthIndex"`
	// DiseaseRisks 疾病风险评估列表
	DiseaseRisks []DiseaseRisk `json:"diseaseRisks"`
	// IllProbability 24 节气患病率
	IllProbability *yunzhen.IllProbability `json:"illProbability"`
	// CharacterMap 舌面象特征，如 face/tongue 的 feature
	CharacterMap map[string]any `json:"characterMap"`
	// BMIEvaluation BMI/身高/体重评估结果
	BMIEvaluation map[string]any `json:"bmiEvaluation"`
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
	// InquiryRound 问诊轮次，从 1 开始
	InquiryRound int `json:"inquiryRound"`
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

// Prejudge 舌面象预判。
//
// 计费：不计费。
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

// Confirm 确认提交舌面象检测，返回预计秒数。
//
// 计费：成功即计费。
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
// 计费：不单独计费（费用在 Confirm 提交检测时产生）。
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
// 计费：回调解析，不计费。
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
// 计费：回调处理，不计费。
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
