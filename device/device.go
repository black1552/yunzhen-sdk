// Package device 实现 7.x 舌面诊设备检测 API（检测报告检索、PDF 报告检索）。
//
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/device/query.html
package device

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// 接口路径。
const (
	PathToken    = "/backend/auth/user/pwd/signin"
	PathPDF      = "/backend/devicecheck/m/report/pdf"
	PathQuery    = "/backend/devicecheck/m/report/query"
	basicAuthHdr = "Basic Y2xvdWRhcHA6MTIzNDU2"
)

// Report 是检测报告检索结果项。
type Report struct {
	// DeviceCode 检测使用的设备编码
	DeviceCode string `json:"deviceCode"`
	// DeviceSn 检测使用的设备序列号，可能为空
	DeviceSn string `json:"deviceSn"`
	// DeviceName 检测使用的设备名称
	DeviceName string `json:"deviceName"`
	// LoginUserCode 检测时设备登录用户编码
	LoginUserCode string `json:"loginUserCode"`
	// LoginUserName 检测时设备登录用户名称
	LoginUserName string `json:"loginUserName"`
	// TeamCode 登录用户所属会员团队编码
	TeamCode string `json:"teamCode"`
	// TeamName 登录用户所属会员团队名称
	TeamName string `json:"teamName"`
	// Name 检测人姓名
	Name string `json:"name"`
	// Sex 检测人性别：1=男，2=女
	Sex int `json:"sex"`
	// Age 检测人年龄
	Age int `json:"age"`
	// Height 检测人身高
	Height float64 `json:"height"`
	// Weight 检测人体重
	Weight float64 `json:"weight"`
	// Time 检测时间
	Time string `json:"time"`
	// PDF 检测 PDF 报告地址
	PDF string `json:"pdf"`
	// HealthIndex 健康指数，越大越健康
	HealthIndex float64 `json:"healthIndex"`
	// ConstitutionNames 体质
	ConstitutionNames string `json:"constitutionNames"`
	// SymptomName 证型
	SymptomName string `json:"symptomName"`
	// TongueFeature 舌象特征描述
	TongueFeature string `json:"tongueFeature"`
	// DiseaseRisks 风险疾病名称
	DiseaseRisks string `json:"diseaseRisks"`
}

// Service 是设备检测报告检索客户端，令牌独立于企业应用令牌。
type Service struct {
	c    *yunzhen.Client
	mu   sync.Mutex
	tok  string
	exp  time.Time
	name string
}

// New 创建设备报告服务。
//
// 示例：
//
//	svc := device.New(core)
//	errs := svc.Login(ctx, "13800000000", "123456")
func New(c *yunzhen.Client) *Service { return &Service{c: c} }

// Login 使用设备 App 账号密码换取数据查询 access_token。
//
// 计费：查询鉴权，不计费。
//
// 密码需为 MD5 大写或小写十六进制字符串，由调用方自行加密后传入。
//
// 示例：
//
//	err := svc.Login(ctx, "13800000000", "e10adc3949ba59abbe56e057f20f883e")
func (s *Service) Login(ctx context.Context, loginName, loginPassword string) error {
	if loginName == "" || loginPassword == "" {
		return errors.New("device: Login 需要 loginName 与 loginPassword")
	}
	q := url.Values{}
	q.Set("loginName", loginName)
	q.Set("loginPassword", loginPassword)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.c.BaseURL()+PathToken, nil)
	if err != nil {
		return fmt.Errorf("device: 构造鉴权请求失败: %w", err)
	}
	req.URL.RawQuery = q.Encode()
	req.Header.Set("Authorization", basicAuthHdr)
	var data yunzhen.AccessTokenData
	if err := s.c.DoRequest(req, &data); err != nil {
		return err
	}
	if data.AccessToken == "" {
		return errors.New("device: 鉴权返回的 access_token 为空")
	}
	ttl := data.ExpiresIn
	if ttl <= 0 {
		ttl = 7200
	}
	s.mu.Lock()
	s.tok = data.AccessToken
	s.name = loginName
	s.exp = time.Now().Add(time.Duration(ttl)*time.Second - 60*time.Second)
	s.mu.Unlock()
	return nil
}

// token 返回当前可用令牌。
//
// 计费：本地令牌读取，不计费。
//
// 示例：
//
//	tk, err := svc.Token(ctx)
func (s *Service) Token(_ context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tok == "" || time.Now().After(s.exp) {
		return "", errors.New("device: 令牌不存在或已过期，请先调用 Login")
	}
	return s.tok, nil
}

// PDFReports 查询检测 PDF 报告地址。
//
// 计费：查询接口，不计费。
//
// size 范围 1-10，默认 1。
//
// 示例：
//
//	urls, err := svc.PDFReports(ctx, "13800000000", 5)
//	for _, u := range urls { log.Println(u) }
func (s *Service) PDFReports(ctx context.Context, phone string, size int) ([]string, error) {
	if phone == "" {
		return nil, errors.New("device: PDFReports 需要 phone")
	}
	q := url.Values{"phone": {phone}}
	if size > 0 {
		q.Set("size", fmt.Sprint(size))
	}
	tk, err := s.Token(ctx)
	if err != nil {
		return nil, err
	}
	var urls []string
	if err := s.c.Get(ctx, PathPDF, q, tk, &urls); err != nil {
		return nil, err
	}
	return urls, nil
}

// Query 查询检测报告。
//
// 计费：查询接口，不计费。
//
// phone 为空时返回当前账号数据权限内的报告；start/end 需同时指定且跨度不超过 30 天，
// 时间格式支持 yyyy-MM-dd HH:mm:ss 等常见写法；size 范围 1-20。
//
// 示例：
//
//	reports, err := svc.Query(ctx, device.QueryOptions{
//	    Phone: "13800000000", Size: 10,
//	})
func (s *Service) Query(ctx context.Context, opt QueryOptions) ([]Report, error) {
	q := url.Values{}
	if opt.Phone != "" {
		q.Set("phone", opt.Phone)
	}
	if opt.Start != "" && opt.End != "" {
		q.Set("start", opt.Start)
		q.Set("end", opt.End)
	} else if opt.Size > 0 {
		q.Set("size", fmt.Sprint(opt.Size))
	}
	tk, err := s.Token(ctx)
	if err != nil {
		return nil, err
	}
	var reports []Report
	if err := s.c.Get(ctx, PathQuery, q, tk, &reports); err != nil {
		return nil, err
	}
	return reports, nil
}

// QueryOptions 是报告检索条件。
type QueryOptions struct {
	// Phone 检测人手机号，为空时返回当前账号权限内报告
	Phone string
	// Start 开始时间，需与 End 同时指定，跨度 ≤ 30 天
	Start string
	// End 结束时间
	End string
	// Size 查询条数 1-20，默认 1；指定时间范围时无效
	Size int
}
