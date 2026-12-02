package yunzhen

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// DoRequest 发送自定义请求并解析统一响应，供特殊鉴权方式的子包使用。
//
// 示例：
//
//	req, _ := http.NewRequest("POST", c.BaseURL()+"/backend/auth/user/pwd/signin", nil)
//	req.URL.RawQuery = url.Values{"loginName": {"u"}}.Encode()
//	var out yunzhen.AccessTokenData
//	err := c.DoRequest(req, &out)
func (c *Client) DoRequest(req *http.Request, out any) error {
	return c.send(req, out)
}

// PostJSONWithHeaders 以 JSON 体提交并附加自定义请求头（如 tenant-code）。
//
// 示例：
//
//	var res diagnosis.LoginResult
//	err := c.PostJSONWithHeaders(ctx, "/api/doctor/login", body,
//	    map[string]string{"tenant-code": "t001"}, &res)
func (c *Client) PostJSONWithHeaders(ctx context.Context, path string, body any, headers map[string]string, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("yunzhen: 序列化请求体失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("yunzhen: 构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.send(req, out)
}

// GetWithHeaders 发起 GET 请求并附加自定义请求头。
//
// 示例：
//
//	var res diagnosis.RecordDetail
//	err := c.GetWithHeaders(ctx, "/api/doctor/medicalRecord/get",
//	    url.Values{"recordNumber": {"R001"}}, map[string]string{"tenant-code": "t001"}, &res)
func (c *Client) GetWithHeaders(ctx context.Context, path string, query url.Values, headers map[string]string, out any) error {
	u := c.cfg.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("yunzhen: 构造请求失败: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.send(req, out)
}
