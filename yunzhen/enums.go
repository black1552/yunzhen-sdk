package yunzhen

import (
	"strconv"
	"strings"
)

// Constitution 是中医体质编码。
type Constitution int

// 单一体质编码。
const (
	ConstitutionPinghe Constitution = 1
	ConstitutionQiyu   Constitution = 2
	ConstitutionQixu   Constitution = 3
	ConstitutionYangxu Constitution = 5
	ConstitutionYinxu  Constitution = 6
	ConstitutionTanshi Constitution = 7
	ConstitutionShire  Constitution = 8
	ConstitutionXueyu  Constitution = 10
	ConstitutionTebing Constitution = 11
)

var constitutionNames = map[Constitution]string{
	1: "平和", 2: "气郁", 3: "气虚", 5: "阳虚", 6: "阴虚", 7: "痰湿",
	8: "湿热", 10: "血瘀", 11: "特禀",
	12: "阳虚湿热", 16: "阳虚湿热夹瘀", 22: "气阴两虚", 23: "气虚血瘀",
	24: "阳虚血瘀", 26: "阴虚血瘀", 27: "痰瘀互结", 28: "湿热血瘀",
	30: "气滞血瘀", 31: "气滞湿阻", 32: "气滞湿热", 33: "气虚痰湿",
	34: "阳虚痰湿", 35: "阴虚痰湿", 36: "阴虚湿热", 37: "气虚湿热",
	38: "阴虚阳亢", 72: "气阴两虚夹瘀", 73: "气滞湿阻夹瘀", 74: "气滞湿热夹瘀",
	75: "气虚痰湿夹瘀", 76: "阳虚痰湿夹瘀", 77: "阴虚痰湿夹瘀", 78: "阴虚湿热夹瘀",
	79: "气虚湿热夹瘀", 80: "阴虚阳亢夹瘀",
}

// String 返回体质中文名。
//
// 示例：
//
//	fmt.Println(yunzhen.ConstitutionQixu.String()) // 气虚
func (c Constitution) String() string { return constitutionNames[c] }

// Valid 判断编码是否已知。
//
// 示例：
//
//	if !c.Valid() { log.Println("未知体质编码") }
func (c Constitution) Valid() bool { _, ok := constitutionNames[c]; return ok }

// IsComposite 判断是否为兼夹体质。
//
// 示例：
//
//	log.Println(yunzhen.Constitution(33).IsComposite()) // true
func (c Constitution) IsComposite() bool {
	switch c {
	case ConstitutionPinghe, ConstitutionQiyu, ConstitutionQixu, ConstitutionYangxu,
		ConstitutionYinxu, ConstitutionTanshi, ConstitutionShire, ConstitutionXueyu, ConstitutionTebing:
		return false
	default:
		return c.Valid()
	}
}

// ParseConstitutionCodes 解析逗号分隔的体质编码串。
//
// 示例：
//
//	codes := yunzhen.ParseConstitutionCodes("3,7")
//	// codes = [Constitution(3) Constitution(7)]
func ParseConstitutionCodes(codes string) []Constitution {
	parts := strings.Split(codes, ",")
	result := make([]Constitution, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		result = append(result, Constitution(n))
	}
	return result
}

// ConstitutionNamesOf 把编码串转换为中文名称列表。
//
// 示例：
//
//	names := yunzhen.ConstitutionNamesOf("3,7")
//	// names = ["气虚" "痰湿"]
func ConstitutionNamesOf(codes string) []string {
	items := ParseConstitutionCodes(codes)
	names := make([]string, 0, len(items))
	for _, c := range items {
		if name := c.String(); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// 性别取值。
const (
	SexUnknown = 0
	SexMale    = 1
	SexFemale  = 2
)

// DiseaseCode 是检测类别编码。
type DiseaseCode string

// 常用检测类别。
const (
	DiseaseCodeConstitution DiseaseCode = "C00.D00"
	DiseaseCodeChild        DiseaseCode = "C02.D00"
	DiseaseCodeHypertension DiseaseCode = "C04.D00"
	DiseaseCodeCoronary     DiseaseCode = "C04.D01"
	DiseaseCodeDiabetes     DiseaseCode = "C04.D02"
	DiseaseCodeSpleen       DiseaseCode = "C07.D00"
	DiseaseCodeChildSpleen  DiseaseCode = "C08.D00"
	DiseaseCodeChildCough   DiseaseCode = "C08.D01"
	DiseaseCodeChildCold    DiseaseCode = "C08.D02"
	DiseaseCodeChildAsthma  DiseaseCode = "C08.D03"
)

// String 实现 fmt.Stringer。
//
// 示例：
//
//	fmt.Println(yunzhen.DiseaseCodeConstitution.String()) // C00.D00
func (d DiseaseCode) String() string { return string(d) }
