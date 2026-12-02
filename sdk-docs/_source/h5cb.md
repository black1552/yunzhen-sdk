# 点数支付回调
## 接口描述
用于舌诊平台回传用户使用点数支付成功的通知
- 参数名称和字段类型固定
- 接收到支付通知，先验证签名，再解密通知数据
- 舌诊平台最多尝试3次回调通知，均无响应则不再通知。
- 充值、支付操作，可通过AI开放平台系统进行对账查询（系统开发中）。
## 接口说明
- 请求地址 系统集成方提供的支付成功后通知地址
- 请求方法 POST
## 请求参数
- 使用form-data方式传参。
| 名称 | 格式 | 是否必须 | 含义 |
| encryptedJson | String | 是 | 使用应用公钥(devrsaPublicKey) 对原文进行RSA加密后的字符串 |
| signEncryptedJson | String | 是 | 使用平台私钥(rsaPrivateKey) 对encryptedJson进行RSA签名后的字符串。 建议开发者接收到请求后对signEncryptedJson 验证签名以保证系统安全性。 |
## 原文实例
```
{
"recordId": "0",
"returnType": 1,
"thirdId": "thirdId"
}
```
## 原文参数
| 名称 | 格式 | 是否必须 | 含义 |
| recordId | String | 是 | 舌诊报告记录唯一标识 |
| returnType | Number | 是 | 固定值1，表示用户个人点数方式支付 |
| thirdId | String | 是 | 用户第三方Id，即集成方用户ID |