package yunzhen

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Callback 是平台回调提交的原始表单三要素。
type Callback struct {
	// OutID 平台回调携带的第三方单据流水号
	OutID string
	// Signature 平台私钥签名，使用平台公钥 rsaPublicKey 验签
	Signature string
	// EncryptData AES 加密的回调原文，用 aesKey 解密
	EncryptData string
}

// CallbackFromRequest 从 HTTP 请求中提取回调三要素。
//
// 示例：
//
//	cb, err := yunzhen.CallbackFromRequest(r)
//	if err != nil {
//	    http.Error(w, err.Error(), http.StatusBadRequest)
//	    return
//	}
func CallbackFromRequest(r *http.Request) (Callback, error) {
	if r == nil {
		return Callback{}, errors.New("yunzhen: 回调请求为空")
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		if err2 := r.ParseForm(); err2 != nil {
			return Callback{}, fmt.Errorf("yunzhen: 解析回调表单失败: %w", err2)
		}
	}
	// ParseMultipartForm 会把较大的表单部件落到临时文件，必须显式清理，
	// 否则高频回调会持续占用磁盘（服务端虽会兜底清理，但库内使用需要注意）。
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	cb := Callback{
		OutID:       strings.TrimSpace(r.FormValue("outId")),
		Signature:   normalizeBase64Field(r.FormValue("signature")),
		EncryptData: normalizeBase64Field(r.FormValue("encryptData")),
	}
	if cb.EncryptData == "" {
		return cb, ErrEmptyEncryptData
	}
	return cb, nil
}

// ParseCallback 验签并解密回调，返回解密后的 JSON 原文。
//
// 配置了 RSAPublicKey 且回调带 signature 时强制验签。
//
// 示例：
//
//	plain, err := c.ParseCallback(cb)
//	if errors.Is(err, yunzhen.ErrSignatureMismatch) {
//	    log.Println("验签失败")
//	}
func (c *Client) ParseCallback(cb Callback) ([]byte, error) {
	if cb.OutID == "" {
		return nil, errors.New("yunzhen: 回调 outId 为空")
	}
	if cb.EncryptData == "" {
		return nil, ErrEmptyEncryptData
	}
	if c.cfg.RSAPublicKey != "" && cb.Signature != "" {
		ok, err := VerifyRSAMD5(cb.OutID, cb.Signature, c.cfg.RSAPublicKey)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrSignatureMismatch
		}
	}
	if c.cfg.AESKey == "" {
		return nil, errors.New("yunzhen: 未配置 AESKey，无法解密回调数据")
	}
	plain, err := AESDecrypt(cb.EncryptData, c.cfg.AESKey)
	if err != nil {
		return nil, err
	}
	return []byte(plain), nil
}

// WriteCallbackSuccess 按平台要求响应纯文本 success。
//
// 示例：
//
//	yunzhen.WriteCallbackSuccess(w)
func WriteCallbackSuccess(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "success")
}

func normalizeBase64Field(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return v
	}
	return strings.ReplaceAll(v, " ", "+")
}
