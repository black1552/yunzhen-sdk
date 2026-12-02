package yunzhen

import (
	"crypto/x509"
	"encoding/pem"
	"testing"

	gaes "github.com/black1552/go-utils/crypto/aes"
	gorsa "github.com/black1552/go-utils/crypto/rsa"
	gob64 "github.com/black1552/go-utils/encoding/base64"
)

func generateAESKey() (string, error) {
	key, err := gaes.GenerateKey(16)
	if err != nil {
		return "", err
	}
	return gob64.Encode(key), nil
}

func newTestKeyPair(t *testing.T) (string, string) {
	t.Helper()
	key, err := gorsa.GenerateKey(2048)
	if err != nil {
		t.Fatalf("生成 RSA 密钥失败: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("序列化私钥失败: %v", err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("序列化公钥失败: %v", err)
	}
	return gob64.Encode(der), gob64.Encode(pubDER)
}

func TestAESRoundTrip(t *testing.T) {
	key, _ := generateAESKey()
	plain := `{"age":20,"sex":1,"diseaseCode":"C00.D00"}`
	cipher, err := AESEncrypt(plain, key)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	got, err := AESDecrypt(cipher, key)
	if err != nil {
		t.Fatalf("解密失败: %v", err)
	}
	if got != plain {
		t.Fatalf("解密结果不一致: %q", got)
	}
}

func TestAESDecryptWrongKey(t *testing.T) {
	k1, _ := generateAESKey()
	k2, _ := generateAESKey()
	cipher, _ := AESEncrypt("hello", k1)
	if _, err := AESDecrypt(cipher, k2); err == nil {
		t.Fatal("错误密钥解密应当失败")
	}
}

func TestRSASignVerify(t *testing.T) {
	priv, pub := newTestKeyPair(t)
	sig, err := SignRSAMD5("10086", priv)
	if err != nil {
		t.Fatalf("签名失败: %v", err)
	}
	ok, err := VerifyRSAMD5("10086", sig, pub)
	if err != nil || !ok {
		t.Fatalf("验签应当通过: ok=%v err=%v", ok, err)
	}
	ok, _ = VerifyRSAMD5("10087", sig, pub)
	if ok {
		t.Fatal("篡改原文后验签应当失败")
	}
}

func TestParsePEMKey(t *testing.T) {
	priv, _ := newTestKeyPair(t)
	der, _ := decodeBase64Loose(priv)
	pemData := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	if _, err := parseRSAPrivateKey(string(pemData)); err != nil {
		t.Fatalf("解析 PEM 私钥失败: %v", err)
	}
}

func TestEncryptJSONRoundTrip(t *testing.T) {
	key, _ := generateAESKey()
	cipher, err := EncryptJSON(key, map[string]any{"age": 20})
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	var got map[string]any
	if err := DecryptJSON(key, cipher, &got); err != nil {
		t.Fatalf("解密失败: %v", err)
	}
	if got["age"].(float64) != 20 {
		t.Fatalf("解密内容异常: %v", got)
	}
}
