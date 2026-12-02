# 安全规范：签名与加解密

体质辨识 API 的主动调用与回调报文都涉及 RSA 签名与 AES 加密。SDK 已全部封装，本节说明规则，便于排障与自研客户端对齐。

## 1. 算法约定

| 场景 | 算法 | 数据格式 | SDK 方法 |
| --- | --- | --- | --- |
| 请求签名 | MD5withRSA（PKCS#1 v1.5） | 签名为 Base64 文本 | `SignRSAMD5(source, privKey)` |
| 回调验签 | MD5withRSA | 同上 | `VerifyRSAMD5(source, sign, pubKey)` |
| 数据加密 | AES/ECB/PKCS5Padding | 输入/输出均 Base64 | `AESEncrypt(plain, aesKey)` |
| 数据解密 | AES/ECB/PKCS5Padding | 同上 | `AESDecrypt(cipher, aesKey)` |

密钥格式：

| 密钥 | 格式 | 说明 |
| --- | --- | --- |
| `devRsaPrivateKey` | Base64(PKCS#8) | 开发者私钥，仅用于签名 |
| `rsaPublicKey` | Base64(X.509 PKIX) | 平台公钥，仅用于验签 |
| `aesKey` | Base64(16/24/32 字节) | 双方共享，用于加解密 |

> SDK 还兼容 PEM 文本（`-----BEGIN PRIVATE KEY-----`）写法，内部会统一转换。

## 2. RSA 签名（请求侧）

`signature` 是对 `OutID` 原文签名后的 Base64 字符串：

~~~text
signature = Base64(RSA_SIGN_MD5(OutID, devRsaPrivateKey))
~~~

~~~go
sig, err := yunzhen.SignRSAMD5("10001", clientCfg.DevRSAPrivateKey)
if err != nil {
	log.Fatal(err)
}
~~~

在 `PrejudgeRequest` / `DetectRequest` 中 `Signature` 留空时，SDK 会自动使用 `DevRSAPrivateKey` 签名。

## 3. RSA 验签（回调侧）

平台回调携带的 `signature` 由**平台私钥**对 `OutID` 签名，第三方使用 `rsaPublicKey` 验签：

~~~go
ok, err := yunzhen.VerifyRSAMD5("10001", signature, pubKeyBase64)
if err != nil {
	log.Fatal(err)
}
if !ok {
	log.Println("验签失败，丢弃该回调")
}
~~~

`ParseCallback` 在配置了 `RSAPublicKey` 且回调带 `signature` 时会自动验签，失败返回 `ErrSignatureMismatch`。

## 4. AES 加解密

~~~go
// 加密：提交检测时的 encryptData
cipher, err := yunzhen.AESEncrypt(`{"age":30,"sex":1,"diseaseCode":"C00.D00"}`, aesKey)

// 解密：回调报文
plain, err := yunzhen.AESDecrypt(cipher, aesKey)
~~~

说明：

- 平台与官方示例使用 AES/ECB/PKCS5Padding，**不是** CBC/GCM，自研实现时务必对齐；
- 密钥必须先 Base64 解码再作为 AES key，长度只能为 16/24/32 字节；
- 解密失败通常由 `aesKey` 错误引起（平台错误码 `2609015`）；
- 解密后再做 JSON 解析，解析失败对应 `2609020`。

## 5. Base64 与 URLDecode

回调表单经 URL 编码传输，`+` 可能被解码为空格。SDK 在 `CallbackFromRequest` 中会把空格还原为 `+`；
官方文档同样提示：数据包含 `%2B`、`%2F` 时需先 URLDecode 再验签/解密。

## 6. 回调处理顺序

~~~text
1) 读取 form：outId / signature / encryptData
2) （如需）URLDecode，把空格还原成 +
3) AES 解密 encryptData
4) RSA 验签 outId + signature
5) 业务处理（按 outId 幂等）
6) 响应 success
~~~

## 7. 依赖工具包

SDK 复用了 `github.com/black1552/go-utils` 中的以下能力，避免重复造轮子：

| 包 | 用途 |
| --- | --- |
| `encoding/base64` | Base64 编解码 |
| `crypto/rsa` | PEM 解析私钥 / 公钥 |
| `util/ptr` | `IntPtr` 等指针工具（SDK 导出为 `yunzhen.IntPtr`） |
| `os/env` | `NewClientFromEnv` 读取环境变量 |

## 8. 安全建议

- 所有密钥仅保存在服务端；
- 回调地址建议加 IP 白名单与幂等表；
- 验签失败不要返回 `success`，让平台重试并触发告警；
- 日志中不要输出完整令牌、私钥与明文报文。
