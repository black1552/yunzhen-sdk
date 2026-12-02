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
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	Ticket       string `json:"ticket"`
}

// LoginResult 是登录结果。
type LoginResult struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
}

// Login 医生登录，ticket 为 AES 加密的 {uid,timestamp}。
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
	RecordNumber     string   `json:"recordNumber,omitempty"`
	LastRecordNumber string   `json:"lastRecordNumber,omitempty"`
	Name             string   `json:"name"`
	Phone            string   `json:"phone"`
	Gender           int      `json:"gender,omitempty"`
	Age              int      `json:"age,omitempty"`
	Height           float64  `json:"height,omitempty"`
	Weight           float64  `json:"weight,omitempty"`
	IDNumber         string   `json:"idNumber,omitempty"`
	Address          string   `json:"address,omitempty"`
	DeptCode         string   `json:"deptCode,omitempty"`
	DeptName         string   `json:"deptName,omitempty"`
	MemberComplaint  string   `json:"memberComplaint,omitempty"`
	MedicalPresent   string   `json:"medicalPresent,omitempty"`
	MedicalHistory   string   `json:"medicalHistory,omitempty"`
	MedicalCheck     []string `json:"medicalCheck,omitempty"`
}

// CreateRecordResult 是新建病历结果。
type CreateRecordResult struct {
	RecordNumber string `json:"recordNumber"`
	PageURL      string `json:"pageUrl"`
}

// CreateRecord 新建病历并返回诊断页面地址。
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
	ID                string     `json:"id"`
	PrescriptionName  string     `json:"prescriptionName"`
	Dosage            float64    `json:"dosage"`
	MedicineUsageName string     `json:"medicineUsageName"`
	MedicineUsageCode string     `json:"medicineUsageCode"`
	FrequencyName     string     `json:"frequencyName"`
	FrequencyCode     string     `json:"frequencyCode"`
	Requirement       string     `json:"requirement"`
	Formula           string     `json:"formula"`
	Origin            string     `json:"origin"`
	Taboo             string     `json:"taboo"`
	Medicines         []Medicine `json:"medicines"`
}

// Medicine 是处方明细。
type Medicine struct {
	ID         string  `json:"id"`
	Sort       int     `json:"sort"`
	MediName   string  `json:"mediName"`
	MediCode   string  `json:"mediCode"`
	Usage      string  `json:"usage"`
	Dosage     float64 `json:"dosage"`
	DosageUnit string  `json:"dosageUnit"`
	Quantity   float64 `json:"quantity"`
	Unit       string  `json:"unit"`
	Price      float64 `json:"price"`
}

// RecordDetail 是病历诊断结果。
type RecordDetail struct {
	SyncAction      string         `json:"syncAction"`
	RecordNumber    string         `json:"recordNumber"`
	TreatmentTime   string         `json:"treatmentTime"`
	Conclusion      string         `json:"conclusion"`
	MemberName      string         `json:"memberName"`
	MemberGender    string         `json:"memberGender"`
	MemberAge       int            `json:"memberAge"`
	MemberHeight    float64        `json:"memberHeight"`
	MemberWeight    float64        `json:"memberWeight"`
	MemberIDNumber  string         `json:"memberIdNumber"`
	MemberPhone     string         `json:"memberPhone"`
	MemberAddress   string         `json:"memberAddress"`
	MemberComplaint string         `json:"memberComplaint"`
	MedicalHistory  string         `json:"medicalHistory"`
	DoctorName      string         `json:"doctorName"`
	DoctorCode      string         `json:"doctorCode"`
	DoctorDeptName  string         `json:"doctorDeptName"`
	DoctorDeptCode  string         `json:"doctorDeptCode"`
	DoctorHosName   string         `json:"doctorHosName"`
	DoctorHosCode   string         `json:"doctorHosCode"`
	ExeDeptName     string         `json:"exeDeptName"`
	ExeDeptCode     string         `json:"exeDeptCode"`
	ICDCode         string         `json:"icdCode"`
	ICDName         string         `json:"icdName"`
	Prescriptions   []Prescription `json:"prescriptions"`
}

// GetRecord 查询病历诊断结果。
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
