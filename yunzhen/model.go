package yunzhen

import "encoding/json"

// IllProbability 是 24 节气患病率。
type IllProbability struct {
	// Scope 整体患病评分
	Scope float64 `json:"scope"`
	// Tip 整体养生提示
	Tip string `json:"tip"`
	// Explanation 患病率机理说明
	Explanation string `json:"explanation"`
	// IllProbabilities 各节气患病率列表
	IllProbabilities []IllProbabilityItem `json:"illProbabilities"`
}

// IllProbabilityItem 是单个节气患病率。
type IllProbabilityItem struct {
	// Name 节气名称，如立春、雨水（共 24 个）
	Name string `json:"name"`
	// Probability 该节气患病率百分比
	Probability int `json:"probability"`
	// Tip 该节气养生提示
	Tip string `json:"tip"`
	// Level 该节气患病概率等级：高/中/低
	Level string `json:"level"`
}

// TreatPlan 是健康指导方案（treatPlanJson 解析后的结构）。
type TreatPlan struct {
	// DiagnosticResults 诊断结果，纯文本，如「气虚」
	DiagnosticResults string `json:"diagnostic_results"`
	// SportsHealthCare 运动保健建议
	SportsHealthCare []TreatPlanSection `json:"sports_health_care"`
	// DietRehabilitation 饮食调养建议（含食材与图片）
	DietRehabilitation []TreatPlanSection `json:"diet_rehabilitation"`
	// DietRehabilitationV2022 饮食调养（2022 新增结构）
	DietRehabilitationV2022 map[string]any `json:"diet_rehabilitation_v2022"`
	// Recuperates 情志与起居调摄
	Recuperates []TreatPlanSection `json:"recuperates"`
	// DrugHealthCare 药物调养（中药单品、复方）
	DrugHealthCare []TreatPlanSection `json:"drug_health_care"`
	// MassageHealthCare 穴位按摩保健
	MassageHealthCare []TreatPlanMassage `json:"massage_health_care"`
	// OccurReason 体质形成原因
	OccurReason []TreatPlanSection `json:"occur_reason"`
	// MainPerformance 主要表现，辅助字段，可不展示
	MainPerformance []TreatPlanSection `json:"main_performance"`
	// Predisposition 易感疾病倾向
	Predisposition []TreatPlanSection `json:"predisposition"`
}

// TreatPlanSection 是通用调养条目。
type TreatPlanSection struct {
	// Message 段落文本，可能带 ①② 序号
	Message string `json:"message"`
	// Items 子项列表（食材、汤药方等），可能为空
	Items []TreatPlanItem `json:"items"`
}

// TreatPlanItem 是调养子项。
type TreatPlanItem struct {
	// Name 子项名称，如「人参」「补中益气汤」
	Name string `json:"name"`
	// Photo 子项图片地址
	Photo string `json:"photo"`
	// Desc 子项描述，如功效/主治/组成，可能含 <br>
	Desc string `json:"desc"`
}

// TreatPlanMassage 是穴位保健条目。
type TreatPlanMassage struct {
	// Message 穴位保健说明文字
	Message string `json:"message"`
	// Photo 穴位图片地址
	Photo string `json:"photo"`
	// Bottom 穴位名称，如「关元穴」
	Bottom string `json:"bottom"`
	// Desc 位置与取穴说明
	Desc string `json:"desc"`
}

// ParseTreatPlan 解析 treatPlanJson 字符串。
//
// 示例：
//
//	plan, err := yunzhen.ParseTreatPlan(result.TreatPlanJSON)
//	if err == nil {
//	    log.Println(plan.DiagnosticResults)
//	}
func ParseTreatPlan(raw string) (*TreatPlan, error) {
	if raw == "" {
		return &TreatPlan{}, nil
	}
	var plan TreatPlan
	if err := json.Unmarshal([]byte(raw), &plan); err != nil {
		return nil, err
	}
	return &plan, nil
}

// CallbackError 是回调中的错误信息。
type CallbackError struct {
	// Code 回调错误码，见错误码文档
	Code int `json:"code"`
	// Msg 回调错误描述
	Msg string `json:"msg"`
}
