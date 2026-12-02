# yunzhen-sdk

云诊科技开放平台 Go SDK：覆盖「体质辨识 / 中医辨识 v1、v2 / 闻诊 / 手诊 / 设备报告检索 / 辅诊系统 / HIS 基础数据 / 研究系统回调」全部接口。

[![Go Reference](https://pkg.go.dev/badge/github.com/black1552/yunzhen-sdk.svg)](https://pkg.go.dev/github.com/black1552/yunzhen-sdk)

## 特性

- 按官方文档章节分包，一个业务包对应一类 API；
- 内置 access_token 缓存与自动刷新、RSA（MD5withRSA）签名验签、AES/ECB/PKCS5 加解密；
- 回调统一封装：提取表单 → 验签 → 解密 → 结构化 → 返回 `success`；
- 每个导出函数都带可直接复制的使用示例；
- 零第三方运行时依赖（仅使用 `github.com/black1552/go-utils` 的工具函数）。

## 安装

```bash
go get github.com/black1552/yunzhen-sdk
```

## 配置

SDK 不使用独立配置文件，直接读取项目**主配置**中的 `yunzhen` 段：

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

```go
client, err := yunzhen.NewClientFromConfigFile("./configs/app.yaml")
if err != nil {
    log.Fatal(err)
}
```

如果项目已经用 viper / koanf 等加载了配置，直接把结果传进来即可，无需再读文件：

```go
client, err := yunzhen.NewClientFromSource(appCfg) // appCfg 为 map[string]any
```

主配置也支持 `.env` 键值格式（`YUNZHEN_DEV_ID=xxx`），同样通过 `NewClientFromConfigFile` 读取。

| 配置项 | 说明 | 环境变量（优先级更高） |
| --- | --- | --- |
| `base_url` | 服务域名，默认 `https://www.ai-tongue.com` | `YUNZHEN_BASE_URL` |
| `dev_id` | 应用 ID（必填） | `YUNZHEN_DEV_ID` |
| `dev_secret` | 应用密钥（必填） | `YUNZHEN_DEV_SECRET` |
| `dev_rsa_private_key` | 开发者私钥，Base64(PKCS#8) | `YUNZHEN_DEV_RSA_PRIVATE_KEY` |
| `rsa_public_key` | 平台公钥，Base64(X.509) | `YUNZHEN_RSA_PUBLIC_KEY` |
| `aes_key` | AES 密钥，Base64 | `YUNZHEN_AES_KEY` |
| `timeout` | HTTP 超时，默认 30s | `YUNZHEN_TIMEOUT` |
| `user_agent` | 自定义 UA | `YUNZHEN_USER_AGENT` |

> 优先级：**环境变量 > 主配置文件 > 默认值**；配置段也支持 `yunzhen_sdk` 或 `sdk.yunzhen` 两种写法。

## 快速开始

```go
package main

import (
    "context"
    "log"

    "github.com/black1552/yunzhen-sdk/physique"
    "github.com/black1552/yunzhen-sdk/yunzhen"
)

func main() {
    core, err := yunzhen.NewClient(yunzhen.Config{
        DevID:            "your_devid",
        DevSecret:        "your_devsecret",
        DevRSAPrivateKey: "your_devRsaPrivateKey",
        RSAPublicKey:     "your_rsaPublicKey",
        AESKey:           "your_aesKey",
    })
    if err != nil {
        log.Fatal(err)
    }

    svc := physique.New(core)
    ctx := context.Background()

    img, _ := yunzhen.FileFromPath("./tongue.png")
    if err := svc.Prejudge(ctx, physique.PrejudgeRequest{
        OutID:     "10001",
        Images:    img,
        ReturnURL: "https://your-domain.com/callback",
    }); err != nil {
        log.Fatal(err)
    }

    seconds, err := svc.Detect(ctx, physique.DetectRequest{
        OutID:       "10001",
        Age:         yunzhen.IntPtr(30),
        Sex:         yunzhen.IntPtr(yunzhen.SexMale),
        DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Println("预计检测秒数:", seconds)
}
```

回调：

```go
http.Handle("/callback", svc.CallbackHandler(func(ctx context.Context, p *physique.CallbackPayload) error {
    if p.IsSuccess() {
        plan, _ := p.Result.TreatPlan()
        log.Println(p.Result.ConstitutionNames, plan.DiagnosticResults)
    }
    return nil // 返回 nil 即响应 success
}))
```

## 模块划分

| 官方章节 | 模块 | 包 |
| --- | --- | --- |
| 6.1 | 体质辨识 API | `physique` |
| 6.2 | 中医辨识 v1 API | `health` |
| 6.3 | 中医辨识 v2 API | `composite` |
| 6.4 | 闻诊 API | `audio` |
| 6.5 | 手诊 API | `hand` |
| 7.1 / 7.2 | 设备检测报告检索 | `device` |
| 9.1 | 辅诊系统 API | `diagnosis` |
| 9.2 | HIS 基础数据 API | `his` |
| 9.3 | AES 加密 | `yunzhen` |
| 10.1 / 10.2 | 研究系统结果回调 | `research` |
| 公共 | 鉴权、签名、错误码 | `yunzhen` |

## 文档

完整接口说明见 [sdk-docs/README.md](sdk-docs/README.md)，
接口覆盖矩阵见 [sdk-docs/12-modules.md](sdk-docs/12-modules.md)。

## 示例

- [examples/physique](examples/physique) — 预判 + 提交检测
- [examples/callback](examples/callback) — 回调接收服务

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