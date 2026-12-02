package yunzhen

import "encoding/json"

// IllProbability 是 24 节气患病率。
type IllProbability struct {
	Scope            float64              `json:"scope"`
	Tip              string               `json:"tip"`
	Explanation      string               `json:"explanation"`
	IllProbabilities []IllProbabilityItem `json:"illProbabilities"`
}

// IllProbabilityItem 是单个节气患病率。
type IllProbabilityItem struct {
	Name        string `json:"name"`
	Probability int    `json:"probability"`
	Tip         string `json:"tip"`
	Level       string `json:"level"`
}

// TreatPlan 是健康指导方案（treatPlanJson 解析后的结构）。
type TreatPlan struct {
	DiagnosticResults       string             `json:"diagnostic_results"`
	SportsHealthCare        []TreatPlanSection `json:"sports_health_care"`
	DietRehabilitation      []TreatPlanSection `json:"diet_rehabilitation"`
	DietRehabilitationV2022 map[string]any     `json:"diet_rehabilitation_v2022"`
	Recuperates             []TreatPlanSection `json:"recuperates"`
	DrugHealthCare          []TreatPlanSection `json:"drug_health_care"`
	MassageHealthCare       []TreatPlanMassage `json:"massage_health_care"`
	OccurReason             []TreatPlanSection `json:"occur_reason"`
	MainPerformance         []TreatPlanSection `json:"main_performance"`
	Predisposition          []TreatPlanSection `json:"predisposition"`
}

// TreatPlanSection 是通用调养条目。
type TreatPlanSection struct {
	Message string          `json:"message"`
	Items   []TreatPlanItem `json:"items"`
}

// TreatPlanItem 是调养子项。
type TreatPlanItem struct {
	Name  string `json:"name"`
	Photo string `json:"photo"`
	Desc  string `json:"desc"`
}

// TreatPlanMassage 是穴位保健条目。
type TreatPlanMassage struct {
	Message string `json:"message"`
	Photo   string `json:"photo"`
	Bottom  string `json:"bottom"`
	Desc    string `json:"desc"`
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
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}
