# yunzhen-sdk

云诊科技开放平台 Go SDK，覆盖官方文档「API 接口集成方式 / 舌面诊设备检测 API / 中医AI辅助诊断系统集成 / 中医AI辅助研究系统集成」中的**全部接口**。

[![Go Reference](https://pkg.go.dev/badge/github.com/black1552/yunzhen-sdk.svg)](https://pkg.go.dev/github.com/black1552/yunzhen-sdk)
[![Go Version](https://img.shields.io/badge/go-1.27%2B-blue)](https://go.dev/dl/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

## 特性

- **按官方章节分包**：6.1 体质辨识、6.2 中医辨识 v1、6.3 中医辨识 v2、6.4 闻诊、6.5 手诊、7.x 设备报告、9.1 辅诊、9.2 HIS、9.3 AES、10.x 研究回调；
- **开箱即用**：内置 access_token 缓存与提前刷新、RSA（MD5withRSA）签名验签、AES/ECB/PKCS5Padding 加解密；
- **回调一站式**：提取表单 → 验签 → 解密 → 解析为结构体 → 响应 `success`，业务只需处理结构体；
- **字段全部带注释**：417 个请求/回调字段均标注含义，IDE 悬浮与 `go doc` 可直接查看；
- **配置零负担**：直接读取项目主配置的 `yunzhen` 段（YAML / JSON / .env / map），不额外维护配置文件；
- **每个导出函数都带使用示例**，复制即可运行；
- 仅依赖标准库与 `github.com/black1552/go-utils` 的工具函数。

## 安装

```bash
go get github.com/black1552/yunzhen-sdk
```

要求 Go 1.27+。

## 快速开始

### 1. 初始化客户端

SDK 直接读取项目主配置中的 `yunzhen` 段：

```go
import (
    "github.com/black1552/yunzhen-sdk/physique"
    "github.com/black1552/yunzhen-sdk/yunzhen"
)

client, err := yunzhen.NewClientFromConfigFile("./configs/app.yaml")
if err != nil {
    log.Fatal(err)
}

svc := physique.New(client)
```

### 2. 舌象预判（不计费）

```go
img, _ := yunzhen.FileFromPath("./tongue.png")

err = svc.Prejudge(ctx, physique.PrejudgeRequest{
    OutID:     "10001",
    Images:    img,
    ReturnURL: "https://your-domain.com/callback",
})
```

### 3. 提交体质检测（计费）

```go
seconds, err := svc.Detect(ctx, physique.DetectRequest{
    OutID:       "10001",
    Age:         yunzhen.IntPtr(30),
    Sex:         yunzhen.IntPtr(yunzhen.SexMale),
    DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
})
```

### 4. 接收回调

```go
http.Handle("/callback", svc.CallbackHandler(func(ctx context.Context, p *physique.CallbackPayload) error {
    if p.IsSuccess() {
        plan, _ := p.Result.TreatPlan()
        log.Println(p.Result.ConstitutionNames, plan.DiagnosticResults)
    }
    return nil // 返回 nil 即响应 success
}))
```

## 配置

### 主配置示例

```yaml
# configs/app.yaml（项目主配置，SDK 只读其中的 yunzhen 段）
server:
  port: 8080

yunzhen:
  base_url: https://www.ai-tongue.com
  dev_id: ${YUNZHEN_DEV_ID}          # 支持 ${ENV} 占位符
  dev_secret: ${YUNZHEN_DEV_SECRET}
  dev_rsa_private_key: ${YUNZHEN_DEV_RSA_PRIVATE_KEY}
  rsa_public_key: ${YUNZHEN_RSA_PUBLIC_KEY}
  aes_key: ${YUNZHEN_AES_KEY}
  timeout: 30s                       # 也支持纯秒数，如 30
  user_agent: demo-app/1.0
```

### 三种初始化方式

```go
// 1) 读取项目主配置文件（YAML / JSON / .env）
client, err := yunzhen.NewClientFromConfigFile("./configs/app.yaml")

// 2) 复用项目已加载的配置（viper / koanf / 自定义解析结果）
client, err := yunzhen.NewClientFromSource(appCfg) // appCfg 为 map[string]any

// 3) 仅使用环境变量（容器 / K8s Secret）
client, err := yunzhen.NewClientFromEnv()
```

也可以先解析再自行构造：`yunzhen.LoadMainConfig(path)`、`yunzhen.ConfigFromSource(src)`。

### 配置项

| 配置项 | 说明 | 环境变量（优先级更高） |
| --- | --- | --- |
| `base_url` | 服务域名，默认 `https://www.ai-tongue.com` | `YUNZHEN_BASE_URL` |
| `dev_id` | 应用 ID（必填） | `YUNZHEN_DEV_ID` |
| `dev_secret` | 应用密钥（必填） | `YUNZHEN_DEV_SECRET` |
| `dev_rsa_private_key` | 开发者私钥，Base64(PKCS#8) 或 PEM | `YUNZHEN_DEV_RSA_PRIVATE_KEY` |
| `rsa_public_key` | 平台公钥，Base64(X.509) 或 PEM | `YUNZHEN_RSA_PUBLIC_KEY` |
| `aes_key` | AES 密钥，Base64（16/24/32 字节） | `YUNZHEN_AES_KEY` |
| `timeout` | HTTP 超时，默认 30s | `YUNZHEN_TIMEOUT` |
| `user_agent` | 自定义 UA | `YUNZHEN_USER_AGENT` |

> 优先级：**环境变量 > 主配置文件 > 默认值**。配置段支持 `yunzhen`、`yunzhen_sdk`、`sdk.yunzhen`；
> 字段名大小写、下划线、连字符等价（`dev_id` / `devID` / `dev-id`）。

## 模块与接口

| 章节 | 模块 | 包 | 主要方法 |
| --- | --- | --- | --- |
| 6.1 | 体质辨识 API | `physique` | `Prejudge` / `Detect` / `CallbackHandler` |
| 6.2 | 中医辨识 v1 API | `health` | `Prejudge` / `Diagnose` / `Inquiry` / `CallbackHandler` |
| 6.3 | 中医辨识 v2 API | `composite` | `Prejudge` / `Confirm` / `Inquiry` / `CallbackHandler` |
| 6.4 | 闻诊 API | `audio` | `Task` / `CallbackHandler` |
| 6.5 | 手诊 API | `hand` | `Prejudge` / `Detect` / `CallbackHandler` |
| 7.1 / 7.2 | 设备检测报告检索 | `device` | `Login` / `PDFReports` / `Query` |
| 9.1 | 辅诊系统 API | `diagnosis` | `Login` / `CreateRecord` / `GetRecord` |
| 9.2 | HIS 基础数据 API | `his` | `NewServer` / `Handler` |
| 9.3 | AES 加密 | `yunzhen` | `AESEncrypt` / `AESDecrypt` / `EncryptJSON` |
| 10.1 / 10.2 | 研究系统结果回调 | `research` | `ParseTongue` / `ParseFace` / `*Handler` |
| 公共 | 鉴权、签名、错误码 | `yunzhen` | `NewClient` / `SignRSAMD5` / `IsAPIError` |

各业务包接口约定一致：

```go
svc := xxx.New(client)   // 创建服务
svc.Prejudge(ctx, req)   // 主动接口
svc.ParseCallback(cb)    // 回调解析
svc.CallbackHandler(fn)  // 回调 HTTP 处理器
```

## 回调类型速查

| 模块 | returnType | 含义 |
| --- | --- | --- |
| 6.1 体质辨识 | 31 / 32 | 预判合格 / 不合格 |
| 6.1 体质辨识 | 1 / 2 | 最终结果 / 错误提示 |
| 6.2 中医辨识 v1 | 31 / 32 / 0 / 1 / 2 | 预判 / 问诊问题 / 结果 / 错误 |
| 6.3 中医辨识 v2 | 31 / 32 / 0 / 1 / 2 | 预判 / 问诊问题 / 结果 / 错误 |
| 6.4 闻诊 | 100 / 101 | 最终结果 / 错误 |
| 6.5 手诊 | 110 / 111 / 100 / 101 | 预判合格 / 不合格 / 结果 / 错误 |

回调统一要求响应纯文本 `success`；平台每 1 秒重试一次、共 3 次。

## 计费说明

| 接口 | 计费规则 |
| --- | --- |
| `physique.Prejudge` / `health.Prejudge` / `composite.Prejudge` / `hand.Prejudge` | **不计费** |
| `physique.Detect` / `health.Diagnose` / `composite.Confirm` / `audio.Task` / `hand.Detect` | **返回成功即计费** |
| `health.Inquiry` / `composite.Inquiry` | 不单独计费（费用在提交检测时产生） |
| `device.PDFReports` / `device.Query` / `device.Login` | 不计费（查询类） |
| `diagnosis.CreateRecord` / `diagnosis.GetRecord` | 文档未列明，以平台商务约定为准 |
| 各包 `ParseCallback` / `CallbackHandler` | 不计费（本地处理） |

> 计费与否均以平台返回 `code=0`（受理成功）为准；预判不合格（`returnType=32`）不会产生检测费用。
> 完整说明见 [sdk-docs/12-modules.md](sdk-docs/12-modules.md)。

## 资源释放

SDK 为每个 `Client` 创建独立 HTTP 连接池，不再使用时调用 `Close` 释放空闲连接：

```go
client, err := yunzhen.NewClient(cfg)
if err != nil {
    log.Fatal(err)
}
defer client.Close()
```

- 自行注入 `Config.HTTPClient` 时，`Close` 不会关闭该客户端（由调用方管理）；
- 回调处理会自动清理 `ParseMultipartForm` 产生的临时文件，无需手动处理。

## 字段注释

所有请求参数与回调结构体（417 个导出字段）均带逐字段注释，例如：

```go
type PrejudgeRequest struct {
    // OutID 第三方单据流水号，全局唯一，检测/回调均以它关联
    OutID string
    // Signature 对 OutID 的 RSA(MD5withRSA) 签名，留空由 SDK 用开发者私钥自动生成
    Signature string
    // ImageType 图片类型：1=文件对象，2=网络图片地址
    ImageType int
    // Images 舌面图片文件（ImageType=1 时必传）
    Images *yunzhen.UploadFile
}
```

命令行查看：

```bash
go doc github.com/black1552/yunzhen-sdk/physique.PrejudgeRequest
go doc github.com/black1552/yunzhen-sdk/composite.CallbackPayload
```

## 文档

| 文档 | 内容 |
| --- | --- |
| [sdk-docs/README.md](sdk-docs/README.md) | 文档总览与目录 |
| [sdk-docs/12-modules.md](sdk-docs/12-modules.md) | 全部模块与接口覆盖矩阵 |
| [sdk-docs/13-config.md](sdk-docs/13-config.md) | 从项目主配置初始化 SDK |
| [sdk-docs/01-quickstart.md](sdk-docs/01-quickstart.md) | 接入准备与完整流程 |
| [sdk-docs/09-error-codes.md](sdk-docs/09-error-codes.md) | 错误码与排查建议 |

## 示例

- [examples/physique](examples/physique) — 预判 + 提交检测
- [examples/callback](examples/callback) — 回调接收服务
- [examples/config](examples/config) — 从项目主配置初始化

## 开发

```bash
go build ./...
go vet ./...
go test ./...
```

## 版本记录

| 版本 | 说明 |
| --- | --- |
| v1.1.1 | 全部请求/回调字段补充注释；README 全面更新 |
| v1.1.0 | 支持从项目主配置（YAML / .env / map）读取 SDK 配置 |
| v1.0.0 | 首个版本，覆盖 6.1 – 10.2 全部接口 |

## 官方接口文档

<https://www.ai-tongue.com/doc_n4t9r9w8/>

## License

MIT

Copyright (c) 2026 black1552

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
