package yunzhen

import (
	"encoding/json"
	"fmt"
)

// EncryptJSON 将任意结构序列化后 AES 加密，返回 encryptData 字符串。
//
// 示例：
//
//	data, err := yunzhen.EncryptJSON(cfg.AESKey, map[string]any{"age": 20, "sex": 1})
func EncryptJSON(aesKey string, v any) (string, error) {
	plain, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("yunzhen: 序列化加密原文失败: %w", err)
	}
	return AESEncrypt(string(plain), aesKey)
}

// DecryptJSON 解密 encryptData 并反序列化到 out。
//
// 示例：
//
//	var payload map[string]any
//	err := yunzhen.DecryptJSON(cfg.AESKey, encryptData, &payload)
func DecryptJSON(aesKey, cipherBase64 string, out any) error {
	plain, err := AESDecrypt(cipherBase64, aesKey)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(plain), out); err != nil {
		return fmt.Errorf("yunzhen: 解析解密数据失败: %w", err)
	}
	return nil
}
