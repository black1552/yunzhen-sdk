// Package diagnosis 实现 9.1 中医AI辅助诊断系统（辅诊）API。
//
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/ai-diagnosis/preface.html
package diagnosis

import (
	"context"
	"errors"
	"net/url"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// 接口路径。
const (
	PathLogin        = "/api/doctor/login"
	PathCreateRecord = "/api/doctor/medicalRecord/create"
	PathGetRecord    = "/api/doctor/medicalRecord/get"
)

// Service 是辅诊系统客户端。
type Service struct {
	c          *yunzhen.Client
	tenantCode string
	token      string
}

// New 创建辅诊系统服务，tenantCode 由云诊科技提供。
//
// 示例：
//
//	svc := diagnosis.New(core, "TENANT001")
func New(c *yunzhen.Client, tenantCode string) *Service {
	return &Service{c: c, tenantCode: tenantCode}
}

// LoginRequest 是医生登录入参。
type LoginRequest struct {
	// ClientID 客户端 ID，由云诊科技提供
	ClientID string `json:"clientId"`
	// ClientSecret 客户端密钥，由云诊科技提供
	ClientSecret string `json:"clientSecret"`
	// Ticket AES 加密的医生登录凭据，原文 {uid,timestamp}
	Ticket string `json:"ticket"`
}

// LoginResult 是登录结果。
type LoginResult struct {
	// AccessToken 授权令牌，建议缓存后使用
	AccessToken string `json:"access_token"`
	// TokenType token 类型，目前为 bearer
	TokenType string `json:"token_type"`
	// RefreshToken 刷新 token，暂未使用
	RefreshToken string `json:"refresh_token"`
	// ExpiresIn 有效期，单位秒
	ExpiresIn int `json:"expires_in"`
	// Scope 授权作用域，目前为 *
	Scope string `json:"scope"`
}

// Login 医生登录，ticket 为 AES 加密的 {uid,timestamp}。
//
// 计费：鉴权接口，不计费。
//
// 示例：
//
//	ticket, _ := yunzhen.EncryptJSON(aesKey, map[string]any{"uid": "D001", "timestamp": time.Now().UnixMilli()})
//	res, err := svc.Login(ctx, diagnosis.LoginRequest{
//	    ClientID: "id", ClientSecret: "secret", Ticket: ticket,
//	})
func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResult, error) {
	if req.ClientID == "" || req.ClientSecret == "" || req.Ticket == "" {
		return nil, errors.New("diagnosis: Login 需要 ClientID、ClientSecret 与 Ticket")
	}
	var res LoginResult
	headers := map[string]string{"tenant-code": s.tenantCode}
	if err := s.c.PostJSONWithHeaders(ctx, PathLogin, req, headers, &res); err != nil {
		return nil, err
	}
	s.token = res.AccessToken
	return &res, nil
}

// CreateRecordRequest 是新建病历入参。
type CreateRecordRequest struct {
	// RecordNumber 病历号，为空时由平台生成
	RecordNumber string `json:"recordNumber,omitempty"`
	// LastRecordNumber 上次病历号，创建复诊病历时使用
	LastRecordNumber string `json:"lastRecordNumber,omitempty"`
	// Name 就诊人姓名
	Name string `json:"name"`
	// Phone 就诊人手机号
	Phone string `json:"phone"`
	// Gender 就诊人性别：1=男，2=女
	Gender int `json:"gender,omitempty"`
	// Age 就诊人年龄
	Age int `json:"age,omitempty"`
	// Height 就诊人身高
	Height float64 `json:"height,omitempty"`
	// Weight 就诊人体重
	Weight float64 `json:"weight,omitempty"`
	// IDNumber 就诊人身份证号
	IDNumber string `json:"idNumber,omitempty"`
	// Address 就诊人详细地址
	Address string `json:"address,omitempty"`
	// DeptCode HIS 用户部门编码
	DeptCode string `json:"deptCode,omitempty"`
	// DeptName HIS 用户部门名称
	DeptName string `json:"deptName,omitempty"`
	// MemberComplaint 主诉
	MemberComplaint string `json:"memberComplaint,omitempty"`
	// MedicalPresent 现病史
	MedicalPresent string `json:"medicalPresent,omitempty"`
	// MedicalHistory 既往史
	MedicalHistory string `json:"medicalHistory,omitempty"`
	// MedicalCheck 辅助检查图片，支持 Base64 或 http(s) 地址数组
	MedicalCheck []string `json:"medicalCheck,omitempty"`
}

// CreateRecordResult 是新建病历结果。
type CreateRecordResult struct {
	// RecordNumber 病历号
	RecordNumber string `json:"recordNumber"`
	// PageURL 中医AI辅助诊断系统病情诊断页面地址
	PageURL string `json:"pageUrl"`
}

// CreateRecord 新建病历并返回诊断页面地址。
//
// 计费：文档未列明计费规则，以平台商务约定为准。
//
// 示例：
//
//	res, err := svc.CreateRecord(ctx, diagnosis.CreateRecordRequest{
//	    Name: "张三", Phone: "13800000000", Age: 30, Gender: 1,
//	})
//	log.Println(res.PageURL)
func (s *Service) CreateRecord(ctx context.Context, req CreateRecordRequest) (*CreateRecordResult, error) {
	if req.Name == "" || req.Phone == "" {
		return nil, errors.New("diagnosis: CreateRecord 需要 Name 与 Phone")
	}
	var res CreateRecordResult
	if err := s.c.PostJSONWithHeaders(ctx, PathCreateRecord, req, s.headers(), &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// Prescription 是处方。
type Prescription struct {
	// ID 处方 ID
	ID string `json:"id"`
	// PrescriptionName 处方名称
	PrescriptionName string `json:"prescriptionName"`
	// Dosage 剂量
	Dosage float64 `json:"dosage"`
	// MedicineUsageName 煎法名称
	MedicineUsageName string `json:"medicineUsageName"`
	// MedicineUsageCode 煎法编码
	MedicineUsageCode string `json:"medicineUsageCode"`
	// FrequencyName 频次名称
	FrequencyName string `json:"frequencyName"`
	// FrequencyCode 频次编码
	FrequencyCode string `json:"frequencyCode"`
	// Requirement 特殊用法
	Requirement string `json:"requirement"`
	// Formula 方解
	Formula string `json:"formula"`
	// Origin 来源
	Origin string `json:"origin"`
	// Taboo 禁忌
	Taboo string `json:"taboo"`
	// Medicines 处方明细列表
	Medicines []Medicine `json:"medicines"`
}

// Medicine 是处方明细。
type Medicine struct {
	// ID 药材 ID
	ID string `json:"id"`
	// Sort 处方内排序
	Sort int `json:"sort"`
	// MediName 药材名称
	MediName string `json:"mediName"`
	// MediCode 药材编码
	MediCode string `json:"mediCode"`
	// Usage 用法
	Usage string `json:"usage"`
	// Dosage 用量
	Dosage float64 `json:"dosage"`
	// DosageUnit 用量单位
	DosageUnit string `json:"dosageUnit"`
	// Quantity 数量
	Quantity float64 `json:"quantity"`
	// Unit 单位
	Unit string `json:"unit"`
	// Price 单价
	Price float64 `json:"price"`
}

// RecordDetail 是病历诊断结果。
type RecordDetail struct {
	// SyncAction 同步动作：ADD=添加，EDIT=修改，DISABLE=作废
	SyncAction string `json:"syncAction"`
	// RecordNumber 病历号
	RecordNumber string `json:"recordNumber"`
	// TreatmentTime 就诊时间
	TreatmentTime string `json:"treatmentTime"`
	// Conclusion 诊断结论
	Conclusion string `json:"conclusion"`
	// MemberName 就诊人姓名
	MemberName string `json:"memberName"`
	// MemberGender 就诊人性别
	MemberGender string `json:"memberGender"`
	// MemberAge 就诊人年龄
	MemberAge int `json:"memberAge"`
	// MemberHeight 就诊人身高
	MemberHeight float64 `json:"memberHeight"`
	// MemberWeight 就诊人体重
	MemberWeight float64 `json:"memberWeight"`
	// MemberIDNumber 就诊人身份证号
	MemberIDNumber string `json:"memberIdNumber"`
	// MemberPhone 就诊人手机号
	MemberPhone string `json:"memberPhone"`
	// MemberAddress 就诊人住址
	MemberAddress string `json:"memberAddress"`
	// MemberComplaint 主诉
	MemberComplaint string `json:"memberComplaint"`
	// MedicalHistory 既往病史
	MedicalHistory string `json:"medicalHistory"`
	// DoctorName 医生姓名
	DoctorName string `json:"doctorName"`
	// DoctorCode 医生编码
	DoctorCode string `json:"doctorCode"`
	// DoctorDeptName 医生部门名称
	DoctorDeptName string `json:"doctorDeptName"`
	// DoctorDeptCode 医生部门编码
	DoctorDeptCode string `json:"doctorDeptCode"`
	// DoctorHosName 医生机构名称
	DoctorHosName string `json:"doctorHosName"`
	// DoctorHosCode 医生机构编码
	DoctorHosCode string `json:"doctorHosCode"`
	// ExeDeptName 执行部门名称
	ExeDeptName string `json:"exeDeptName"`
	// ExeDeptCode 执行部门编码
	ExeDeptCode string `json:"exeDeptCode"`
	// ICDCode 中医编码（GB/T 21）
	ICDCode string `json:"icdCode"`
	// ICDName 中医名称
	ICDName string `json:"icdName"`
	// Prescriptions 处方列表
	Prescriptions []Prescription `json:"prescriptions"`
}

// GetRecord 查询病历诊断结果。
//
// 计费：文档未列明计费规则，以平台商务约定为准。
//
// 示例：
//
//	detail, err := svc.GetRecord(ctx, "R2024031314492484221")
//	log.Println(detail.Conclusion, detail.ICDName)
func (s *Service) GetRecord(ctx context.Context, recordNumber string) (*RecordDetail, error) {
	if recordNumber == "" {
		return nil, errors.New("diagnosis: GetRecord 需要 recordNumber")
	}
	q := url.Values{"recordNumber": {recordNumber}}
	var detail RecordDetail
	if err := s.c.GetWithHeaders(ctx, PathGetRecord, q, s.headers(), &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

func (s *Service) headers() map[string]string {
	h := map[string]string{"tenant-code": s.tenantCode}
	if s.token != "" {
		h["Authorization"] = "Bearer " + s.token
	}
	return h
}

// DecryptTicket 解析 AES 加密的医生登录凭据，便于服务端排查。
//
// 示例：
//
//	var cred struct{ UID string `json:"uid"`; Timestamp int64 `json:"timestamp"` }
//	err := diagnosis.DecryptTicket(aesKey, ticket, &cred)
func DecryptTicket(aesKey, ticket string, out any) error {
	return yunzhen.DecryptJSON(aesKey, ticket, out)
}
