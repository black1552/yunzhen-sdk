// Package physique 实现 6.1 体质辨识 API。
//
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/apiapp/physique/home.html
package physique

import "github.com/black1552/yunzhen-sdk/yunzhen"

// 回调 returnType 取值。
const (
	ReturnTypeResult     = 1
	ReturnTypeError      = 2
	ReturnTypePrejudgeOK = 31
	ReturnTypePrejudgeNG = 32
)

// PrejudgeRequest 是舌象预判入参。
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

// DetectRequest 是体质检测提交入参。
type DetectRequest struct {
	OutID       string
	Signature   string
	EncryptData string
	Age         *int
	Sex         *int
	DiseaseCode string
}

// Result 是 returnType=1 时的检测结果。
type Result struct {
	ConstitutionCodes     string                  `json:"constitutionCodes"`
	ConstitutionNames     string                  `json:"constitutionNames"`
	ConstitutionCurveSort int                     `json:"constitutionCurveSort"`
	ConstitutionDescribe  string                  `json:"constitutionDescribe"`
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
//	plan, err := payload.Result.TreatPlan()
//	for _, s := range plan.SportsHealthCare {
//	    log.Println(s.Message)
//	}
func (r *Result) TreatPlan() (*yunzhen.TreatPlan, error) {
	if r == nil {
		return &yunzhen.TreatPlan{}, nil
	}
	return yunzhen.ParseTreatPlan(r.TreatPlanJSON)
}

// CallbackPayload 是回调报文解密后的结构。
type CallbackPayload struct {
	OutID      string                 `json:"outId"`
	ReturnType int                    `json:"returnType"`
	Result     *Result                `json:"result"`
	Error      *yunzhen.CallbackError `json:"error"`
}

// IsSuccess 判断是否最终结果。
//
// 示例：
//
//	if p.IsSuccess() {
//	    log.Println(p.Result.ConstitutionNames)
//	}
func (p *CallbackPayload) IsSuccess() bool {
	return p != nil && p.ReturnType == ReturnTypeResult && p.Result != nil
}

// IsPrejudgeOK 判断预判是否合格。
//
// 示例：
//
//	if p.IsPrejudgeOK() { // 可以继续调用 Detect
//	}
func (p *CallbackPayload) IsPrejudgeOK() bool {
	return p != nil && p.ReturnType == ReturnTypePrejudgeOK
}

// ErrorMessage 返回错误文本。
//
// 示例：
//
//	if p.ReturnType == physique.ReturnTypeError {
//	    log.Println(p.ErrorMessage())
//	}
func (p *CallbackPayload) ErrorMessage() string {
	if p == nil || p.Error == nil {
		return ""
	}
	return p.Error.Msg
}
