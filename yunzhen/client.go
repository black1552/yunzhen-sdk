package yunzhen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL 是云诊开放平台默认服务域名。
const DefaultBaseURL = "https://www.ai-tongue.com"

// PathToken 是企业应用获取 access_token 的路径。
const PathToken = "/backend/auth/invoker/pwd/signin"

// Config 汇总客户端所需参数。
type Config struct {
	// BaseURL 服务域名，默认 https://www.ai-tongue.com
	BaseURL string // 默认 https://www.ai-tongue.com
	// DevID 应用 ID（企业管理后台创建 API 应用后获得）
	DevID string // 应用 ID（必填）
	// DevSecret 应用密钥
	DevSecret string // 应用密钥（必填）
	// DevRSAPrivateKey 开发者 RSA 私钥（Base64 PKCS#8 或 PEM 文本），用于请求签名
	DevRSAPrivateKey string // Base64(PKCS#8)，用于请求签名
	// RSAPublicKey 平台 RSA 公钥（Base64 X.509 或 PEM 文本），用于回调验签
	RSAPublicKey string // Base64(X.509)，用于回调验签
	// AESKey AES 密钥（Base64，解码后 16/24/32 字节），用于加解密
	AESKey string // Base64，用于 encryptData 加解密
	// HTTPClient 自定义 HTTP 客户端，为 nil 时使用默认客户端
	HTTPClient *http.Client // 可选
	// Timeout HTTP 请求超时时间，默认 30s
	Timeout time.Duration // 默认 30s
	// UserAgent HTTP User-Agent，默认 yunzhen-go-sdk/1.0
	UserAgent string // 默认 yunzhen-go-sdk/1.0
}

// Client 是所有业务包的公共客户端，并发安全。
type Client struct {
	cfg  Config
	http *http.Client

	mu          sync.Mutex
	token       string
	tokenExpire time.Time

	// ownsHTTP 表示 http.Client 由 SDK 创建，Close 时需要释放其连接池。
	ownsHTTP bool
}

// NewClient 创建客户端。
//
// 示例：
//
//	c, err := yunzhen.NewClient(yunzhen.Config{DevID: "id", DevSecret: "secret"})
//	if err != nil {
//	    log.Fatal(err)
//	}
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.DevID) == "" || strings.TrimSpace(cfg.DevSecret) == "" {
		return nil, errors.New("yunzhen: DevID 与 DevSecret 不能为空")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.UserAgent == "" {
		cfg.UserAgent = "yunzhen-go-sdk/1.0"
	}
	ownsHTTP := false
	if cfg.HTTPClient == nil {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		// 使用独立的 Transport（克隆默认配置），Close 时只释放本客户端的连接池，
		// 不影响 http.DefaultClient 与其他组件。
		tr := http.DefaultTransport
		if base, ok := http.DefaultTransport.(*http.Transport); ok {
			tr = base.Clone()
			ownsHTTP = true
		}
		cfg.HTTPClient = &http.Client{Timeout: timeout, Transport: tr}
	}
	return &Client{cfg: cfg, http: cfg.HTTPClient, ownsHTTP: ownsHTTP}, nil
}

// Close 释放客户端持有的空闲 HTTP 连接。
//
// 仅当 HTTPClient 由 SDK 创建时才会关闭连接池；调用方自行注入的 HTTPClient 不会被关闭。
// 建议在客户端不再使用时调用，避免长连接长期占用文件描述符：
//
// 示例：
//
//	client, err := yunzhen.NewClient(cfg)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer client.Close()
func (c *Client) Close() error {
	if c == nil || c.http == nil {
		return nil
	}
	if c.ownsHTTP {
		c.http.CloseIdleConnections()
	}
	return nil
}

// Config 返回客户端副本配置。
//
// 示例：
//
//	cfg := c.Config()
//	log.Println(cfg.BaseURL)
func (c *Client) Config() Config { return c.cfg }

// BaseURL 返回当前服务域名。
//
// 示例：
//
//	log.Println(c.BaseURL())
func (c *Client) BaseURL() string { return c.cfg.BaseURL }

// Result 是平台统一响应结构。
type Result struct {
	// Code 平台状态码，0 表示成功
	Code int `json:"code"`
	// Msg 提示信息
	Msg string `json:"msg"`
	// Data 响应数据（原样 JSON，解码到具体类型后使用）
	Data json.RawMessage `json:"data"`
}

// SignOrUse 返回签名：signature 非空则直接使用，否则用开发者私钥对 outID 签名。
//
// 示例：
//
//	sig, err := c.SignOrUse("10001", "")
func (c *Client) SignOrUse(outID, signature string) (string, error) {
	if signature != "" {
		return signature, nil
	}
	if c.cfg.DevRSAPrivateKey == "" {
		return "", errors.New("yunzhen: signature 为空且未配置 DevRSAPrivateKey")
	}
	return SignRSAMD5(outID, c.cfg.DevRSAPrivateKey)
}

// PostForm 以表单方式提交并自动携带 access_token。
//
// 示例：
//
//	var out struct{ Seconds int `json:"data"` }
//	err := c.PostForm(ctx, "/backend/xxx", url.Values{"outId": {"1"}}, &out)
func (c *Client) PostForm(ctx context.Context, path string, form url.Values, out any) error {
	return c.postFormWithHeaders(ctx, path, form, nil, true, out)
}

// PostFormNoAuth 以表单方式提交但不携带 access_token，用于鉴权类接口。
//
// 示例：
//
//	var tk yunzhen.AccessTokenData
//	err := c.PostFormNoAuth(ctx, yunzhen.PathToken, url.Values{"devid": {"a"}, "devsecret": {"b"}}, &tk)
func (c *Client) PostFormNoAuth(ctx context.Context, path string, form url.Values, out any) error {
	return c.postFormWithHeaders(ctx, path, form, nil, false, out)
}

// PostFormWithHeaders 以表单方式提交并附加自定义请求头（如 tenant-code）。
//
// 示例：
//
//	err := c.PostFormWithHeaders(ctx, "/api/doctor/medicalRecord/create", form,
//	    map[string]string{"tenant-code": "t001"}, &res)
func (c *Client) PostFormWithHeaders(ctx context.Context, path string, form url.Values, headers map[string]string, out any) error {
	return c.postFormWithHeaders(ctx, path, form, headers, true, out)
}

func (c *Client) postFormWithHeaders(ctx context.Context, path string, form url.Values, headers map[string]string, auth bool, out any) error {
	var body io.Reader
	contentType := "application/x-www-form-urlencoded; charset=utf-8"
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, body)
	if err != nil {
		return fmt.Errorf("yunzhen: 构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", contentType)
	if auth {
		token, err := c.AccessToken(ctx)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.send(req, out)
}

// PostMultipart 以 multipart/form-data 提交字段与文件，并携带 access_token。
//
// 示例：
//
//	img, _ := yunzhen.FileFromPath("./tongue.png")
//	err := c.PostMultipart(ctx, "/backend/xxx",
//	    map[string]string{"outId": "1"},
//	    map[string]*yunzhen.UploadFile{"images": img}, nil)
func (c *Client) PostMultipart(ctx context.Context, path string, fields map[string]string, files map[string]*UploadFile, out any) error {
	return c.PostMultipartWithHeaders(ctx, path, fields, files, nil, out)
}

// PostMultipartWithHeaders 在 PostMultipart 基础上附加自定义请求头。
//
// 示例：
//
//	err := c.PostMultipartWithHeaders(ctx, path, fields, files,
//	    map[string]string{"tenant-code": "t001"}, nil)
func (c *Client) PostMultipartWithHeaders(ctx context.Context, path string, fields map[string]string, files map[string]*UploadFile, headers map[string]string, out any) error {
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	closed := false
	closeWriter := func() error {
		if closed {
			return nil
		}
		closed = true
		return mw.Close()
	}
	// 异常路径也要写完 multipart 结束边界，避免留下未关闭的 writer。
	defer func() { _ = closeWriter() }()
	for k, v := range fields {
		if v == "" {
			continue
		}
		if err := mw.WriteField(k, v); err != nil {
			return fmt.Errorf("yunzhen: 写入字段 %s 失败: %w", k, err)
		}
	}
	for k, f := range files {
		if f == nil || len(f.Data) == 0 {
			continue
		}
		name := f.Filename
		if name == "" {
			name = k
		}
		part, err := mw.CreateFormFile(k, name)
		if err != nil {
			return fmt.Errorf("yunzhen: 写入文件 %s 失败: %w", k, err)
		}
		if _, err := part.Write(f.Data); err != nil {
			return fmt.Errorf("yunzhen: 写入文件内容 %s 失败: %w", k, err)
		}
	}
	if err := closeWriter(); err != nil {
		return fmt.Errorf("yunzhen: 关闭表单失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(body.Bytes()))
	if err != nil {
		return fmt.Errorf("yunzhen: 构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	token, err := c.AccessToken(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.send(req, out)
}

// Get 发起 GET 请求并携带指定令牌（设备报告类接口使用自有令牌）。
//
// 示例：
//
//	err := c.Get(ctx, "/backend/devicecheck/m/report/pdf",
//	    url.Values{"phone": {"13800000000"}}, "device-token", &urls)
func (c *Client) Get(ctx context.Context, path string, query url.Values, token string, out any) error {
	u := c.cfg.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("yunzhen: 构造请求失败: %w", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "bearer "+token)
	}
	return c.send(req, out)
}

func (c *Client) send(req *http.Request, out any) error {
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("yunzhen: 请求 %s 失败: %w", req.URL.Path, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("yunzhen: 读取响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return &APIError{Code: -1, Msg: fmt.Sprintf("HTTP %d", resp.StatusCode), StatusCode: resp.StatusCode, Raw: string(data)}
	}
	var res Result
	if err := json.Unmarshal(data, &res); err != nil {
		return fmt.Errorf("yunzhen: 解析响应失败: %w（原始响应：%s）", err, Truncate(string(data), 512))
	}
	if res.Code != CodeSuccess {
		return &APIError{Code: res.Code, Msg: res.Msg, StatusCode: resp.StatusCode, Raw: string(data)}
	}
	if out != nil && len(res.Data) > 0 && string(res.Data) != "null" {
		if err := json.Unmarshal(res.Data, out); err != nil {
			return fmt.Errorf("yunzhen: 解析业务数据失败: %w（原始数据：%s）", err, Truncate(string(res.Data), 512))
		}
	}
	return nil
}

// Truncate 截断字符串，用于日志与错误信息。
//
// 示例：
//
//	log.Println(yunzhen.Truncate(resp, 200))
func Truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
