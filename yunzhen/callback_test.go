package yunzhen

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func newCallbackClient(t *testing.T) *Client {
	t.Helper()
	priv, pub := newTestKeyPair(t)
	key, _ := generateAESKey()
	c, err := NewClient(Config{
		DevID: "dev", DevSecret: "secret",
		DevRSAPrivateKey: priv, RSAPublicKey: pub, AESKey: key,
	})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	return c
}

func TestParseCallback(t *testing.T) {
	c := newCallbackClient(t)
	outID := "12856269978664960"
	plain := `{"outId":"` + outID + `","returnType":1,"result":{"constitutionNames":"气虚痰湿"}}`
	cipher, err := AESEncrypt(plain, c.cfg.AESKey)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	sig, _ := SignRSAMD5(outID, c.cfg.DevRSAPrivateKey)

	got, err := c.ParseCallback(Callback{OutID: outID, Signature: sig, EncryptData: cipher})
	if err != nil {
		t.Fatalf("解析回调失败: %v", err)
	}
	if !strings.Contains(string(got), "气虚痰湿") {
		t.Fatalf("解密内容异常: %s", got)
	}
}

func TestParseCallbackBadSignature(t *testing.T) {
	c := newCallbackClient(t)
	cipher, _ := AESEncrypt(`{"outId":"1","returnType":31}`, c.cfg.AESKey)
	_, err := c.ParseCallback(Callback{OutID: "1", Signature: "invalid-signature", EncryptData: cipher})
	if !errors.Is(err, ErrSignatureMismatch) {
		t.Fatalf("期望验签失败，实际: %v", err)
	}
}

func TestCallbackFromRequest(t *testing.T) {
	form := url.Values{"outId": {"1"}, "signature": {"s"}, "encryptData": {"a+b"}}
	req := httptest.NewRequest(http.MethodPost, "/cb", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cb, err := CallbackFromRequest(req)
	if err != nil {
		t.Fatalf("解析表单失败: %v", err)
	}
	if cb.EncryptData != "a+b" {
		t.Fatalf("加号还原失败: %q", cb.EncryptData)
	}
}

func TestCallbackFromRequestMultipart(t *testing.T) {
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	_ = mw.WriteField("outId", "1")
	_ = mw.WriteField("signature", "sig")
	_ = mw.WriteField("encryptData", "abc+def")
	if err := mw.Close(); err != nil {
		t.Fatalf("构造 multipart 失败: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/cb", body)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	cb, err := CallbackFromRequest(req)
	if err != nil {
		t.Fatalf("解析 multipart 回调失败: %v", err)
	}
	if cb.OutID != "1" || cb.Signature != "sig" {
		t.Fatalf("字段解析异常: %+v", cb)
	}
	if cb.EncryptData != "abc+def" {
		t.Fatalf("Base64 还原异常: %q", cb.EncryptData)
	}
	if req.MultipartForm == nil {
		t.Fatal("multipart 表单未被解析")
	}
}
