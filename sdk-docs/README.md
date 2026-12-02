# 云诊科技开放平台 · Go SDK 文档

> 官方文档：<https://www.ai-tongue.com/doc_n4t9r9w8/>
> 整理时间：2026-12，与仓库源码一一对应；如有出入以官方文档为准。

## 一、SDK 简介

本 SDK 覆盖云诊开放平台文档「API 接口集成方式 / 舌面诊设备检测 API / 中医AI辅助诊断系统集成 / 中医AI辅助研究系统集成」
中列出的**全部**接口，并按官方章节分包：

| 官方章节 | 模块 | Go 包 | 说明 |
| --- | --- | --- | --- |
| 6.1 | 体质辨识 API | [`physique`](../physique) | 舌象预判 + 体质检测 + 结果回调 |
| 6.2 | 中医辨识 v1 API | [`health`](../health) | 舌象预判 + 舌诊 + 问诊 + 回调 |
| 6.3 | 中医辨识 v2 API | [`composite`](../composite) | 舌面象预判 + 确认提交 + 问诊 + 回调 |
| 6.4 | 闻诊 API | [`audio`](../audio) | 咳声/朗读声检测 + 回调 |
| 6.5 | 手诊 API | [`hand`](../hand) | 手象预判 + 确认提交 + 回调 |
| 7.1 | 检测 PDF 报告检索 | [`device`](../device) | 设备账号令牌 + PDF 地址查询 |
| 7.2 | 检测报告检索 | [`device`](../device) | 设备账号令牌 + 报告列表查询 |
| 9.1 | 辅诊系统 API | [`diagnosis`](../diagnosis) | 医生登录 / 新建病历 / 查询诊断结果 |
| 9.2 | HIS 基础数据 API | [`his`](../his) | 机构/科室/人员/药材/库存 对接助手 |
| 9.3 | AES 加密 | [`yunzhen`](../yunzhen) | AES/ECB/PKCS5Padding 实现 |
| 10.1 | 舌诊结果回调 | [`research`](../research) | 研究系统舌诊回调解析 |
| 10.2 | 面诊结果回调 | [`research`](../research) | 研究系统面诊回调解析 |
| 公共 | 鉴权、签名、错误 | [`yunzhen`](../yunzhen) | access_token、RSA、AES、APIError |

模块级接口清单见 [12-modules.md](./12-modules.md)。

## 二、安装

~~~bash
go get github.com/yunzhen/yunzhen-sdk
~~~

依赖：`github.com/black1552/go-utils`（Base64、RSA PEM、环境变量、指针工具）。

## 三、快速开始（以 6.1 体质辨识为例）

~~~go
package main

import (
    "context"
    "log"

    "github.com/yunzhen/yunzhen-sdk/physique"
    "github.com/yunzhen/yunzhen-sdk/yunzhen"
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
        Sex:         yunzhen.IntPtr(1),
        DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Println("预计检测秒数:", seconds)
}
~~~

回调服务：

~~~go
http.Handle("/callback", svc.CallbackHandler(func(ctx context.Context, p *physique.CallbackPayload) error {
    if p.IsSuccess() {
        plan, _ := p.Result.TreatPlan()
        log.Println(p.Result.ConstitutionNames, plan.DiagnosticResults)
    }
    return nil
}))
~~~

## 四、仓库结构

| 路径 | 说明 |
| --- | --- |
| `yunzhen/` | 公共内核：客户端、鉴权、HTTP、加解密、回调基础设施、枚举、模型 |
| `physique/` | 6.1 体质辨识 API |
| `health/` | 6.2 中医辨识 v1 API |
| `composite/` | 6.3 中医辨识 v2 API |
| `audio/` | 6.4 闻诊 API |
| `hand/` | 6.5 手诊 API |
| `device/` | 7.1 / 7.2 设备检测报告检索 |
| `diagnosis/` | 9.1 辅诊系统 API |
| `his/` | 9.2 HIS 基础数据对接 |
| `research/` | 10.1 / 10.2 研究系统回调 |
| `sdk-docs/` | 本文档 |

每个业务包都遵循同一模式：

~~~go
svc := xxx.New(core)        // 创建服务
svc.Prejudge(ctx, req)      // 主动接口
svc.ParseCallback(cb)       // 回调解析
svc.CallbackHandler(fn)     // 回调 HTTP 处理器
~~~

## 五、文档目录

| 文档 | 内容 |
| --- | --- |
| [01-quickstart.md](./01-quickstart.md) | 接入准备、完整流程、SDK 能力 |
| [02-auth.md](./02-auth.md) | 鉴权与令牌缓存 |
| [03-security.md](./03-security.md) | RSA 签名、AES 加解密、回调验签 |
| [04-prejudge.md](./04-prejudge.md) | 6.1 舌象预判接口 |
| [05-detect.md](./05-detect.md) | 6.1 体质检测提交接口 |
| [06-callback.md](./06-callback.md) | 6.1 结果回调 |
| [07-data-models.md](./07-data-models.md) | Go 数据结构 |
| [08-enums.md](./08-enums.md) | 体质编码、检测类别 |
| [09-error-codes.md](./09-error-codes.md) | 错误码 |
| [10-faq.md](./10-faq.md) | 常见问题 |
| [11-samples.md](./11-samples.md) | 完整示例 |
| [12-modules.md](./12-modules.md) | **全部模块与接口覆盖矩阵** |
| [13-config.md](./13-config.md) | 从项目主配置（YAML / .env / map）初始化 SDK |
| [_source/](./_source) | 官方文档原始抓取文本 |

## 六、版本与约束

- Go 1.27+；
- `OutID` 全局唯一，重复提交返回 `2609002`；
- `Signature` 留空时 SDK 自动用 `DevRSAPrivateKey` 对 `OutID` 签名；
- 回调 1 秒重试一次、共 3 次，业务返回 `nil` 即响应 `success`；
- 检测类接口（`Detect` / `Diagnose` / `Confirm` / `Task` / 手诊 `Detect`）返回成功即计费。
