# 6.1 舌象预判接口

## 接口描述

用于预判上传的舌象是否合格，**建议预判合格后再调用体质检测接口**，避免无效计费。

接口立即响应受理结果，预判结论通过回调异步推送（`returnType=31/32`）。

## 接口说明

| 项目 | 值 |
| --- | --- |
| 请求地址 | `https://www.ai-tongue.com/backend/interfacesvc/i/tongue/secret/task/pre` |
| 请求方法 | `POST`，`form-data` |
| 请求头 | `Authorization: Bearer {access_token}` |
| 计费 | 不计费 |
| SDK | `physique.Service.Prejudge(ctx, PrejudgeRequest)` |

## 请求参数

| 参数名 | 变量 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| 第三方单据流水号 | `outId` | String | 是 | 全局唯一 |
| 签名 | `signature` | String | 是 | 对 `outId` 的 RSA 签名 |
| 图片类型 | `imageType` | Number | 否 | 1 文件（默认）/ 2 网络地址 |
| 舌面图片 | `images` | File | 否 | `imageType=1` 时必传 |
| 舌下图片 | `backImages` | File | 否 | `imageType=1` 时有效 |
| 舌面图片地址 | `imageUrl` | String | 否 | `imageType=2` 时必传 |
| 舌下图片地址 | `backImageUrl` | String | 否 | `imageType=2` 时有效 |
| 结果接收地址 | `returnUrl` | String | 是 | 公网可访问 |

## Go 结构体

~~~go
type PrejudgeRequest struct {
    OutID        string
    Signature    string              // 留空自动签名
    ImageType    int                // 0 自动推断
    Images       *yunzhen.UploadFile
    BackImages   *yunzhen.UploadFile
    ImageURL     string
    BackImageURL string
    ReturnURL    string
}
~~~

## 示例一：文件上传

~~~go
img, err := yunzhen.FileFromPath("./tongue_front.png")
if err != nil {
    log.Fatal(err)
}
back, _ := yunzhen.FileFromPath("./tongue_back.png")

err = svc.Prejudge(ctx, physique.PrejudgeRequest{
    OutID:      "20261202001",
    Images:     img,
    BackImages: back,
    ReturnURL:  "https://your-domain.com/yunzhen/callback",
})
~~~

## 示例二：网络图片

~~~go
err = svc.Prejudge(ctx, physique.PrejudgeRequest{
    OutID:        "20261202002",
    ImageType:    2,
    ImageURL:     "https://your-cdn.com/tongue_front.png",
    BackImageURL: "https://your-cdn.com/tongue_back.png",
    ReturnURL:    "https://your-domain.com/yunzhen/callback",
})
~~~

## 响应

| 参数 | 变量 | 类型 | 说明 |
| --- | --- | --- | --- |
| 错误码 | `code` | Number | 0 成功 |
| 提示信息 | `msg` | String | 成功时为「成功」 |
| 数据 | `data` | Object | 一般忽略 |

`Prejudge` 只返回 `error`，`code != 0` 时返回 `*yunzhen.APIError`：

~~~go
if err := svc.Prejudge(ctx, req); err != nil {
    if yunzhen.IsAPIError(err) {
        log.Println("错误码:", yunzhen.CodeOf(err))
    }
}
~~~

## 注意事项

- 预判结论只在回调中返回；
- `OutID` 全平台唯一，重复提交返回 `2609002`；
- 图片过小（<300KB）或模糊会导致预判失败，错误码见 [09-error-codes.md](./09-error-codes.md)。
