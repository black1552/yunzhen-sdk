# 6.1 体质检测提交接口

## 接口描述

- 提交舌象检测任务，必须先调用预判接口；
- 立即响应受理结果，检测结果通过回调推送；
- **返回成功即计费**。

## 接口说明

| 项目 | 值 |
| --- | --- |
| 请求地址 | `https://www.ai-tongue.com/backend/interfacesvc/i/tongue/secret/task/do/simple` |
| 请求方法 | `POST`，`form-data` |
| 请求头 | `Authorization: Bearer {access_token}` |
| 计费 | 成功即计费 |
| SDK | `physique.Service.Detect(ctx, DetectRequest) (int, error)` |

## 请求参数

| 参数名 | 变量 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| 第三方单据流水号 | `outId` | String | 是 | 与预判一致 |
| 签名 | `signature` | String | 是 | 对 `outId` 的 RSA 签名 |
| 加密数据 | `encryptData` | String | 否 | AES 加密后的 JSON |

### encryptData 原文

| 参数 | 变量 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| 年龄 | `age` | Integer | 否 | ≥ 0 |
| 性别 | `sex` | Integer | 否 | 0 未知 / 1 男 / 2 女 |
| 检测类别 | `diseaseCode` | String | 否 | 默认 `C00.D00` |

~~~json
{ "age": 20, "sex": 1, "diseaseCode": "C00.D00" }
~~~

## Go 结构体

~~~go
type DetectRequest struct {
    OutID       string
    Signature   string  // 留空自动签名
    EncryptData string  // 留空自动生成
    Age         *int
    Sex         *int
    DiseaseCode string
}
~~~

## 示例

~~~go
seconds, err := svc.Detect(ctx, physique.DetectRequest{
    OutID:       "20261202001",
    Age:         yunzhen.IntPtr(30),
    Sex:         yunzhen.IntPtr(yunzhen.SexMale),
    DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
})
if err != nil {
    log.Fatal(err)
}
log.Printf("预计 %d 秒完成检测", seconds)
~~~

自行生成 `encryptData`：

~~~go
data, err := physique.BuildEncryptData(aesKey, yunzhen.IntPtr(30), yunzhen.IntPtr(yunzhen.SexFemale), "C00.D00")
~~~

## 响应

| 参数 | 变量 | 类型 | 说明 |
| --- | --- | --- | --- |
| 错误码 | `code` | Number | 0 成功 |
| 提示信息 | `msg` | String | 成功时为「成功」 |
| 数据 | `data` | Number | 预计完成检测剩余秒数 |

~~~json
{ "code": 0, "data": 20, "msg": "成功" }
~~~

## 注意事项

- `OutID` 必须与预判一致；
- 结果通过回调 `returnType=1` 推送，失败为 `2`；
- 重复提交返回 `2609002`；
- 提交成功即计费，无法回退。
