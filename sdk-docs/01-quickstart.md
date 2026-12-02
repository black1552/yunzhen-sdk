# 快速开始

## 1. 接入准备

| 项目 | 配置字段 | 说明 |
| --- | --- | --- |
| 应用 ID | `Config.DevID` | 企业管理后台创建 API 应用后获得 |
| 应用密钥 | `Config.DevSecret` | 同上 |
| 开发者私钥 | `Config.DevRSAPrivateKey` | Base64(PKCS#8)，请求签名 |
| 平台公钥 | `Config.RSAPublicKey` | Base64(X.509)，回调验签 |
| AES 密钥 | `Config.AESKey` | Base64，encryptData 加解密 |

密钥支持 Base64(DER)、PEM 文本两种写法，SDK 内部统一处理。

## 2. 初始化内核客户端

所有业务包共用同一个 `*yunzhen.Client`。推荐直接读项目主配置（SDK 只取其中的 `yunzhen` 段）：

~~~go
core, err := yunzhen.NewClientFromConfigFile("./configs/app.yaml")
~~~

也可以手工填配置：

~~~go
core, err := yunzhen.NewClient(yunzhen.Config{
    DevID:            os.Getenv("YUNZHEN_DEV_ID"),
    DevSecret:        os.Getenv("YUNZHEN_DEV_SECRET"),
    DevRSAPrivateKey: os.Getenv("YUNZHEN_DEV_RSA_PRIVATE_KEY"),
    RSAPublicKey:     os.Getenv("YUNZHEN_RSA_PUBLIC_KEY"),
    AESKey:           os.Getenv("YUNZHEN_AES_KEY"),
})
if err != nil {
    log.Fatal(err)
}
~~~

或直接使用环境变量版本：

~~~go
core, err := yunzhen.NewClientFromEnv()
~~~

支持的变量：`YUNZHEN_BASE_URL`、`YUNZHEN_DEV_ID`、`YUNZHEN_DEV_SECRET`、
`YUNZHEN_DEV_RSA_PRIVATE_KEY`、`YUNZHEN_RSA_PUBLIC_KEY`、`YUNZHEN_AES_KEY`、`YUNZHEN_TIMEOUT`。

## 3. 按业务创建服务

| 业务 | 代码 |
| --- | --- |
| 6.1 体质辨识 | `physique.New(core)` |
| 6.2 中医辨识 v1 | `health.New(core)` |
| 6.3 中医辨识 v2 | `composite.New(core)` |
| 6.4 闻诊 | `audio.New(core)` |
| 6.5 手诊 | `hand.New(core)` |
| 7.x 设备报告 | `device.New(core)` |
| 9.1 辅诊系统 | `diagnosis.New(core, tenantCode)` |
| 9.2 HIS 对接 | `his.NewServer(aesKey)` |
| 10.x 研究回调 | `research.New(core)` |

## 4. 完整流程（以 6.1 为例）

### 步骤 1：鉴权

SDK 在首次调用业务接口时自动获取并缓存 access_token：

~~~go
token, err := core.AccessToken(ctx)
// 需要强制刷新时：core.RefreshAccessToken(ctx)
~~~

### 步骤 2：舌象预判（不计费）

~~~go
svc := physique.New(core)
img, _ := yunzhen.FileFromPath("./tongue.png")

err = svc.Prejudge(ctx, physique.PrejudgeRequest{
    OutID:     "10001",
    Images:    img,
    ReturnURL: "https://your-domain.com/callback",
})
~~~

预判结论通过回调推送：`ReturnTypePrejudgeOK`（31）可继续；`ReturnTypePrejudgeNG`（32）建议终止。

### 步骤 3：提交体质检测（计费）

~~~go
seconds, err := svc.Detect(ctx, physique.DetectRequest{
    OutID:       "10001",
    Age:         yunzhen.IntPtr(30),
    Sex:         yunzhen.IntPtr(yunzhen.SexMale),
    DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
})
~~~

### 步骤 4：接收回调

~~~go
http.Handle("/callback", svc.CallbackHandler(func(ctx context.Context, p *physique.CallbackPayload) error {
    if p.IsSuccess() {
        plan, _ := p.Result.TreatPlan()
        log.Println(p.Result.ConstitutionNames, plan.DiagnosticResults)
    }
    return nil // 返回 nil 即响应 success
}))
~~~

## 5. SDK 能力一览

| 包 | 主要方法 |
| --- | --- |
| `yunzhen` | `NewClient` / `NewClientFromEnv` / `AccessToken` / `RefreshAccessToken` / `Login` |
| `yunzhen` | `SignRSAMD5` / `VerifyRSAMD5` / `AESEncrypt` / `AESDecrypt` / `EncryptJSON` / `DecryptJSON` |
| `yunzhen` | `CallbackFromRequest` / `Client.ParseCallback` / `WriteCallbackSuccess` |
| `physique` | `Prejudge` / `Detect` / `ParseCallback` / `CallbackHandler` / `BuildEncryptData` |
| `health` | `Prejudge` / `Diagnose` / `Inquiry` / `ParseCallback` / `CallbackHandler` |
| `composite` | `Prejudge` / `Confirm` / `Inquiry` / `ParseCallback` / `CallbackHandler` |
| `audio` | `Task` / `ParseCallback` / `CallbackHandler` |
| `hand` | `Prejudge` / `Detect` / `ParseCallback` / `CallbackHandler` |
| `device` | `Login` / `Token` / `PDFReports` / `Query` |
| `diagnosis` | `Login` / `CreateRecord` / `GetRecord` |
| `his` | `NewServer` / `Decode` / `Encode` / `Handler` |
| `research` | `ParseTongue` / `ParseFace` / `TongueHandler` / `FaceHandler` |

## 6. 重试与幂等

| 场景 | 平台行为 | 业务建议 |
| --- | --- | --- |
| 回调未响应 | 1 秒后重试，共 3 次 | 按 `OutID` + `ReturnType` 幂等 |
| `OutID` 重复 | 返回 `2609002` | 生成全局唯一单号 |
| 令牌过期 | 返回 `1200001` | `RefreshAccessToken` 后重试一次 |
| 网络超时 | — | 使用 `context.WithTimeout` |

## 7. 计费说明

- 预判接口（`Prejudge`）不计费；
- 检测类接口（`Detect` / `Diagnose` / `Confirm` / `Task`）返回成功即计费。
