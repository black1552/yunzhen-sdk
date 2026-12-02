package yunzhen

import (
	"errors"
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
