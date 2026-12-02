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

// DetectRequest 是体质检测提交入参。
type DetectRequest struct {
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

// Result 是 returnType=1 时的检测结果。
type Result struct {
	// ConstitutionCodes 体质编码，多个以逗号分隔
	ConstitutionCodes string `json:"constitutionCodes"`
	// ConstitutionNames 体质名称，如「气虚痰湿」
	ConstitutionNames string `json:"constitutionNames"`
	// ConstitutionCurveSort 体质曲线排序
	ConstitutionCurveSort int `json:"constitutionCurveSort"`
	// ConstitutionDescribe 体质描述
	ConstitutionDescribe string `json:"constitutionDescribe"`
	// SingleConfig 单一体质编码，逗号分隔
	SingleConfig string `json:"singleConfig"`
	// SingleConfigName 单一体质名称，逗号分隔
	SingleConfigName string `json:"singleConfigName"`
	// TreatPlanJSON 健康指导方案 JSON 字符串，用 TreatPlan() 解析
	TreatPlanJSON string `json:"treatPlanJson"`
	// Feature 舌象特征分析
	Feature string `json:"feature"`
	// IllProbability 24 节气患病率
	IllProbability *yunzhen.IllProbability `json:"illProbability"`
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
	// OutID 第三方单据流水号
	OutID string `json:"outId"`
	// ReturnType 回调类型：31 预判合格 / 32 不合格 / 1 结果 / 2 错误
	ReturnType int `json:"returnType"`
	// Result 检测结果，returnType=1 时有值
	Result *Result `json:"result"`
	// Error 错误信息，returnType=2 或 32 时有值
	Error *yunzhen.CallbackError `json:"error"`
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
