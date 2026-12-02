# 常见问题

## 返回「验签错误，请确认开发者 rsa 私钥（devRsaPrivateKey）正确」怎么办

1. 确认配置的是开发参数中的 `devRsaPrivateKey`，不是平台公钥；
2. 确认签名原文就是 `OutID` 字符串本身，不拼接时间戳；
3. 算法为 MD5withRSA，可直接使用 SDK 的 `SignRSAMD5`；
4. 私钥支持 Base64(PKCS#8) 与 PEM 文本两种写法。

~~~go
sig, err := yunzhen.SignRSAMD5("10001", cfg.DevRSAPrivateKey)
if err != nil {
    log.Fatal(err)
}
~~~

## 返回「解密错误，请确认 aeskey 正确」怎么办

1. 确认 `Config.AESKey` 是开发参数中的 `aesKey`（Base64 文本）；
2. 确认解密后是合法 JSON，否则会报 `2609020`；
3. 自研客户端时使用 AES/ECB/PKCS5Padding，不是 CBC 或 GCM。

## 回调验签失败

- 使用开发参数中的 `rsaPublicKey` 验签；
- 数据包含 `%2B`、`%2F` 时需先 URLDecode，SDK 会把空格还原为 `+`；
- 验签原文是 `outId`，不是整个报文。

## 回调解密失败

- 确认 `aesKey` 与应用一致；
- 确认先 URLDecode 再解密；
- 解密失败通常是密钥错误或报文被截断。

## 什么情况下开始计费

- `Detect`（体质检测提交）返回成功即计费；
- `Prejudge`（舌象预判）不计费；
- 推荐先预判，合格后再检测。

## 回调为什么必须返回 success

平台每 1 秒重试一次、共 3 次，收到 `success` 才停止。使用 `CallbackHandler` 时业务函数返回 `nil` 即自动响应 `success`。

## 预判与检测必须使用同一个 outId 吗

必须。检测依赖预判阶段上传的图片，`outId` 不一致会返回 `2609021` 或 `2609022`。

## 令牌会过期吗，需要自己刷新吗

`expires_in` 约 1799 秒，SDK 自动缓存并提前 60 秒刷新；需要强制刷新时调用 `RefreshAccessToken`。

## 可以并发调用吗

可以，`Client` 并发安全；但请为每次调用传入带超时的 `context`，避免请求悬挂。

## 图片有什么要求

- 清晰彩色照，舌面必传、舌下可选；
- 文件过小（如 300KB 以下）容易触发 `205 系统内部错误`；
- 网络图片需公网可访问，支持 http/https。

## 如何切换服务域名

~~~go
client, _ := yunzhen.NewClient(yunzhen.Config{
    BaseURL:   "https://test.ai-tongue.com",
    DevID:     "...",
    DevSecret: "...",
})
~~~
