# 结果回调
## 接口描述
- 此接口由第三方提供，用于接收平台返回的结果数据。
- 一般来说，平台返回给第三方数据时每隔1秒通知一次，共计通知3次，直到响应success则不再通知。
## 接口说明
- 请求地址： 第三方提供
- 请求头：无
- 请求方式： POST
## 请求参数
- 使用form-data方式传参。
| 参数名 | 变量 | 类型 | 必填 | 描述
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识
| 签名 | signature | String | 是 | 对outId进行RSA签名后得到的字符串。这里使用的是平台私钥签名，第三方应该使用平台公钥（rsaPublicKey）验签
| 结果加密数据 | encryptData | String | 是 | 需要使用AES进行解密。解密算法请参考“资源下载”。根据原文中returnType字段的值不同，则返回类型不同，详见下面请求示例
- encryptData对应原文中returnType字段各个值的含义如下表：
| 类型 | 含义
| returnType=110 | 预判结果合法
| returnType=111 | 预判结果不合法
| returnType=100 | 最终结果
| returnType=101 | 错误提示
## 请求示例
### 1、预判结果合法
#### 原文示例
[CODE] { "outId": "25121202", "returnType": 110 }
#### 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识
| 返回类型 | returnType | Number | 是 | returnType=110表示预判是手象，可以继续调用“确认提交接口”。
### 2、预判结果不合法
#### 原文示例
[CODE] { "error": { "main": { "code": 210, "msg": "图片不符合要求(模糊)" }, "muzhiLeft": { "code": 200, "msg": "" }, "muzhiRight": { "co...
#### 参数说明
基础参数
| 参数名 | 变量 | 类型 | 必填 | 描述
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识
| 返回类型 | returnType | Number | 是 | returnType=111表示预判不是手象。此时不建议再调用“确认提交接口”，因为仅仅会得出同样的错误提示
| 错误信息 | error | Object | 是 | 详见错误参数
错误参数
| 参数名 | 变量 | 类型 | 必填 | 描述
| 总体错误信息 | main | Object | 是 | code=200表示成功，其他表示失败；详见msg字段描述
| 左手手掌错误信息 | zhangLeft | Object | 否 | 同上
| 左手拇指错误信息 | muzhiLeft | Object | 否 | 同上
| 左手四指错误信息 | sizhiLeft | Object | 否 | 同上
| 右手手掌错误信息 | zhangRight | Object | 否 | 同上
| 右手拇指错误信息 | muzhiRight | Object | 否 | 同上
| 右手四指错误信息 | sizhiRight | Object | 否 | 同上
### 3、最终结果
#### 原文示例
[CODE] { "outId": "25121202", "result": { "comResult": { "risk": "1、肝胆疾病：肝炎、脂肪肝等。\n2、呼吸系统：支气管炎、肺炎、肺部钙化灶等。\n3、内分泌系统：高脂血症等。\n4、提示...
#### 参数说明
基础参数
| 参数名 | 变量 | 类型 | 必填 | 描述
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识
| 返回类型 | returnType | Number | 是 | returnType=100表示是最终结果
| 结果 | result | Object | 是 | 详见结果参数
结果参数
| 参数名 | 变量 | 类型 | 必填 | 描述
| 整体解读 | comResult | Object | 是 | 详见整体解读详情
整体解读详情
| 参数名 | 变量 | 类型 | 必填 | 描述
| 风险提示 | risk | String | 是 | -
### 4、错误提示
#### 原文示例
[CODE] { "error": { "main": { "code": 210, "msg": "图片不符合要求(模糊)" }, "muzhiLeft": { "code": 200, "msg": "" }, "muzhiRight": { "co...
#### 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识
| 返回类型 | returnType | Number | 是 | returnType=101表示检测错误
| 错误信息 | error | Object | 是 | 详见错误信息