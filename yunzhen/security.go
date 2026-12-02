package yunzhen

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"

	gorsa "github.com/black1552/go-utils/crypto/rsa"
	gob64 "github.com/black1552/go-utils/encoding/base64"
)

// 平台加解密规则（与官方 Java 示例一致）：
//   - AES：AES/ECB/PKCS5Padding，密钥为 Base64 解码后的字节，密文输出 Base64。
//   - RSA 签名：MD5withRSA，私钥为 Base64(PKCS#8)，签名输出 Base64。
//   - RSA 验签：MD5withRSA，公钥为 Base64(X.509)。

// SignRSAMD5 使用 RSA 私钥对明文签名（MD5withRSA）。
//
// 示例：
//
//	sig, err := yunzhen.SignRSAMD5("10001", cfg.DevRSAPrivateKey)
//	if err != nil {
//	    log.Fatal(err)
//	}
func SignRSAMD5(source, privateKeyBase64 string) (string, error) {
	priv, err := parseRSAPrivateKey(privateKeyBase64)
	if err != nil {
		return "", err
	}
	digest := md5.Sum([]byte(source))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.MD5, digest[:])
	if err != nil {
		return "", fmt.Errorf("yunzhen: RSA 签名失败: %w", err)
	}
	return gob64.Encode(sig), nil
}

// VerifyRSAMD5 使用公钥验证签名（MD5withRSA）。
//
// 示例：
//
//	ok, err := yunzhen.VerifyRSAMD5("10001", signature, cfg.RSAPublicKey)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	log.Println("验签结果:", ok)
func VerifyRSAMD5(source, signatureBase64, publicKeyBase64 string) (bool, error) {
	pub, err := parseRSAPublicKey(publicKeyBase64)
	if err != nil {
		return false, err
	}
	sig, err := decodeBase64Loose(signatureBase64)
	if err != nil {
		return false, nil
	}
	digest := md5.Sum([]byte(source))
	if err := rsa.VerifyPKCS1v15(pub, crypto.MD5, digest[:], sig); err != nil {
		return false, nil
	}
	return true, nil
}

// AESEncrypt 使用 AES/ECB/PKCS5Padding 加密并返回 Base64 密文。
//
// 示例：
//
//	cipher, err := yunzhen.AESEncrypt(`{"age":20,"sex":1}`, cfg.AESKey)
func AESEncrypt(plain, keyBase64 string) (string, error) {
	block, err := newAESBlock(keyBase64)
	if err != nil {
		return "", err
	}
	data := pkcs5Pad([]byte(plain), block.BlockSize())
	out := make([]byte, len(data))
	for i := 0; i < len(data); i += block.BlockSize() {
		block.Encrypt(out[i:i+block.BlockSize()], data[i:i+block.BlockSize()])
	}
	return gob64.Encode(out), nil
}

// AESDecrypt 解密 Base64 密文并返回明文。
//
// 示例：
//
//	plain, err := yunzhen.AESDecrypt(cipherText, cfg.AESKey)
func AESDecrypt(cipherBase64, keyBase64 string) (string, error) {
	block, err := newAESBlock(keyBase64)
	if err != nil {
		return "", err
	}
	data, err := decodeBase64Loose(cipherBase64)
	if err != nil {
		return "", fmt.Errorf("yunzhen: 密文 Base64 解码失败: %w", err)
	}
	if len(data) == 0 || len(data)%block.BlockSize() != 0 {
		return "", errors.New("yunzhen: 密文长度不合法，无法按 AES 分组解密")
	}
	out := make([]byte, len(data))
	for i := 0; i < len(data); i += block.BlockSize() {
		block.Decrypt(out[i:i+block.BlockSize()], data[i:i+block.BlockSize()])
	}
	out, err = pkcs5Unpad(out, block.BlockSize())
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func newAESBlock(keyBase64 string) (cipher.Block, error) {
	key, err := decodeBase64Loose(keyBase64)
	if err != nil {
		return nil, fmt.Errorf("yunzhen: AES 密钥 Base64 解码失败: %w", err)
	}
	if n := len(key); n != 16 && n != 24 && n != 32 {
		return nil, fmt.Errorf("yunzhen: AES 密钥长度必须为 16/24/32 字节，当前 %d 字节", n)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("yunzhen: 初始化 AES 失败: %w", err)
	}
	return block, nil
}

func pkcs5Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	pad := make([]byte, padding)
	for i := range pad {
		pad[i] = byte(padding)
	}
	return append(data, pad...)
}

func pkcs5Unpad(data []byte, blockSize int) ([]byte, error) {
	n := len(data)
	if n == 0 || n%blockSize != 0 {
		return nil, errors.New("yunzhen: 密文长度不合法")
	}
	padding := int(data[n-1])
	if padding == 0 || padding > blockSize || padding > n {
		return nil, errors.New("yunzhen: 解密数据填充非法，请检查 aesKey 是否正确")
	}
	for _, b := range data[n-padding:] {
		if int(b) != padding {
			return nil, errors.New("yunzhen: 解密数据填充非法，请检查 aesKey 是否正确")
		}
	}
	return data[:n-padding], nil
}

func parseRSAPrivateKey(keyBase64 string) (*rsa.PrivateKey, error) {
	pemData, err := keyToPEM(keyBase64, "PRIVATE KEY")
	if err != nil {
		return nil, fmt.Errorf("yunzhen: RSA 私钥解析失败: %w", err)
	}
	key, err := gorsa.ParsePrivateKeyPEM(pemData)
	if err != nil {
		return nil, fmt.Errorf("yunzhen: RSA 私钥解析失败，请确认是 Base64(PKCS#8) 或 PEM: %w", err)
	}
	return key, nil
}

func parseRSAPublicKey(keyBase64 string) (*rsa.PublicKey, error) {
	pemData, err := keyToPEM(keyBase64, "PUBLIC KEY")
	if err != nil {
		return nil, fmt.Errorf("yunzhen: RSA 公钥解析失败: %w", err)
	}
	key, err := gorsa.ParsePublicKeyPEM(pemData)
	if err != nil {
		return nil, fmt.Errorf("yunzhen: RSA 公钥解析失败，请确认是 Base64(X.509) 或 PEM: %w", err)
	}
	return key, nil
}

func keyToPEM(key, pemType string) ([]byte, error) {
	if strings.Contains(key, "-----BEGIN") {
		return []byte(strings.ReplaceAll(key, `\n`, "\n")), nil
	}
	der, err := decodeBase64Loose(key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: pemType, Bytes: der}), nil
}

func decodeBase64Loose(s string) ([]byte, error) {
	s = strings.NewReplacer("\r", "", "\n", "", " ", "", "\t", "").Replace(s)
	if s == "" {
		return nil, errors.New("yunzhen: Base64 内容为空")
	}
	return gob64.Decode(s)
}
