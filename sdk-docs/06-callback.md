# 6.1 结果回调（平台 → 第三方）

## 接口描述

- 由**第三方提供**，接收平台推送的预判与检测结果；
- 平台每 1 秒重试一次，共 3 次，收到 `success` 停止；
- 报文以 `form-data` 提交。

## 接口说明

| 项目 | 值 |
| --- | --- |
| 请求地址 | 第三方 `returnUrl` |
| 请求方法 | `POST` |
| 期望响应 | 纯文本 `success` |
| SDK | `physique.Service.CallbackHandler(fn)` / `ParseCallback(cb)` |

## 请求参数

| 参数 | 变量 | 类型 | 说明 |
| --- | --- | --- | --- |
| 单据流水号 | `outId` | String | 第三方唯一标识 |
| 签名 | `signature` | String | 平台私钥签名，用 `rsaPublicKey` 验签 |
| 加密数据 | `encryptData` | String | 用 `aesKey` 解密 |

## returnType 取值

| 常量 | 值 | 含义 |
| --- | --- | --- |
| `physique.ReturnTypePrejudgeOK` | 31 | 预判合格，可继续提交 |
| `physique.ReturnTypePrejudgeNG` | 32 | 预判不合格 |
| `physique.ReturnTypeResult` | 1 | 最终结果 |
| `physique.ReturnTypeError` | 2 | 错误提示 |

## 解密后的报文

### 预判合格（31）

~~~json
{ "outId": "1", "returnType": 31 }
~~~

### 预判不合格（32）

~~~json
{
  "error": { "code": 206, "msg": "图片不是舌下（请拍摄带有舌下的、清晰的彩色照！）" },
  "outId": "2",
  "returnType": 32
}
~~~

### 最终结果（1）

~~~json
{
  "outId": "12856269978664960",
  "returnType": 1,
  "result": {
    "constitutionCodes": "33",
    "constitutionNames": "气虚痰湿",
    "constitutionCurveSort": 33,
    "singleConfig": "3,7",
    "singleConfigName": "气虚,痰湿",
    "treatPlanJson": "[{\"diagnostic_results\":\"气虚\"}]",
    "feature": "正常舌色，舌质淡红",
    "illProbability": { "scope": 38, "illProbabilities": [] }
  }
}
~~~

### 错误提示（2）

~~~json
{ "error": { "code": 300, "msg": "未分析出健康状态" }, "outId": "1", "returnType": 2 }
~~~

## 结果字段

| 参数 | 变量 | 类型 | 说明 |
| --- | --- | --- | --- |
| 体质编码 | `constitutionCodes` | String | 逗号分隔 |
| 体质名称 | `constitutionNames` | String | 如「气虚痰湿」 |
| 曲线排序 | `constitutionCurveSort` | Integer | 雷达图排序 |
| 体质描述 | `constitutionDescribe` | String | — |
| 单一编码 | `singleConfig` | String | 逗号分隔 |
| 单一名称 | `singleConfigName` | String | 与上对应 |
| 健康指导方案 | `treatPlanJson` | String | JSON 字符串 |
| 舌象特征 | `feature` | String | — |
| 节气患病率 | `illProbability` | Object | `scope`/`tip`/`explanation`/`illProbabilities` |

## Go 处理示例

~~~go
http.Handle("/callback", svc.CallbackHandler(func(ctx context.Context, p *physique.CallbackPayload) error {
    switch p.ReturnType {
    case physique.ReturnTypePrejudgeOK:
        log.Println("预判合格:", p.OutID)
    case physique.ReturnTypePrejudgeNG:
        log.Println("预判失败:", p.ErrorMessage())
    case physique.ReturnTypeResult:
        plan, err := p.Result.TreatPlan()
        if err != nil {
            return err
        }
        log.Println(p.Result.ConstitutionNames, plan.DiagnosticResults)
    case physique.ReturnTypeError:
        log.Println("检测失败:", p.ErrorMessage())
    }
    return nil
}))
~~~

自行解析：

~~~go
cb, err := yunzhen.CallbackFromRequest(r)
if err != nil {
    http.Error(w, err.Error(), http.StatusBadRequest)
    return
}
payload, err := svc.ParseCallback(cb)
if errors.Is(err, yunzhen.ErrSignatureMismatch) {
    http.Error(w, "invalid signature", http.StatusBadRequest)
    return
}
// ... 业务处理
yunzhen.WriteCallbackSuccess(w)
~~~

## 处理约定

| 项目 | 约定 |
| --- | --- |
| 响应 | 纯文本 `success` |
| 顺序 | 验签 → 解密 → 业务 → 响应 |
| 幂等 | 按 `OutID` + `ReturnType` 幂等 |
| 超时 | 1 秒内返回 |
