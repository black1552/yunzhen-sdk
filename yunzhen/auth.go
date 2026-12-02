package yunzhen

import (
	"context"
	"errors"
	"net/url"
	"time"
)

// AccessTokenData 是获取 access_token 的响应数据。
type AccessTokenData struct {
	// AccessToken 授权访问 token（JWT）
	AccessToken string `json:"access_token"`
	// TokenType token 类型，目前固定为 bearer
	TokenType string `json:"token_type"`
	// RefreshToken 刷新 token（部分场景未使用）
	RefreshToken string `json:"refresh_token"`
	// ExpiresIn token 有效期，单位秒
	ExpiresIn int `json:"expires_in"`
	// Scope 授权作用域，目前为 *
	Scope string `json:"scope"`
	// JTI token 唯一标识
	JTI string `json:"jti"`
}

// Login 调用鉴权接口换取 token，不读缓存。
//
// 计费：鉴权接口，不计费。
//
// 示例：
//
//	data, err := c.Login(ctx)
//	fmt.Println(data.AccessToken, data.ExpiresIn)
func (c *Client) Login(ctx context.Context) (*AccessTokenData, error) {
	form := url.Values{}
	form.Set("devid", c.cfg.DevID)
	form.Set("devsecret", c.cfg.DevSecret)

	var data AccessTokenData
	if err := c.PostFormNoAuth(ctx, PathToken, form, &data); err != nil {
		return nil, err
	}
	if data.AccessToken == "" {
		return nil, errors.New("yunzhen: 鉴权返回的 access_token 为空")
	}
	return &data, nil
}

// AccessToken 返回可用的 access_token，内部带缓存并在过期前自动刷新。
//
// 计费：鉴权接口，不计费（命中缓存时不发起请求）。
//
// 示例：
//
//	token, err := c.AccessToken(ctx)
func (c *Client) AccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.tokenExpire) {
		return c.token, nil
	}
	data, err := c.Login(ctx)
	if err != nil {
		return "", err
	}
	ttl := data.ExpiresIn
	if ttl <= 0 {
		ttl = 1799
	}
	skew := 60 * time.Second
	if time.Duration(ttl)*time.Second <= skew {
		skew = 0
	}
	c.token = data.AccessToken
	c.tokenExpire = time.Now().Add(time.Duration(ttl)*time.Second - skew)
	return c.token, nil
}

// RefreshAccessToken 强制刷新令牌缓存。
//
// 计费：鉴权接口，不计费。
//
// 示例：
//
//	_, err := c.RefreshAccessToken(ctx)
func (c *Client) RefreshAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	c.token = ""
	c.tokenExpire = time.Time{}
	c.mu.Unlock()
	return c.AccessToken(ctx)
}
