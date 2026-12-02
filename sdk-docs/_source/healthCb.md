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
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 签名 | signature | String | 是 | 对outId进行RSA签名后得到的字符串。这里使用的是平台私钥签名，第三方应该使用平台公钥（rsaPublicKey）验签 |
| 结果加密数据 | encryptData | String | 是 | 需要使用AES进行解密。解密算法请参考“资源下载”。根据原文中returnType字段的值不同，则返回类型不同，详见下面请求示例 |
- encryptData对应原文中returnType字段各个值的含义如下表：
| 类型 | 含义 |
| returnType=31 | 预判是舌象 |
| returnType=32 | 预判不是舌象 |
| returnType=0 | 问诊问题 |
| returnType=1 | 最终结果 |
| returnType=2 | 错误提示 |
## 请求示例
### 1、预判是舌象
#### 原文示例
```
{
"outId": "1",
"returnType": 31
}
```
#### 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=31表示预判是舌象。可以继续调用“舌诊接口” |
### 2、预判不是舌象
#### 原文示例
```
{
"error": {
"code": 206,
"msg": "图片不是舌下（请拍摄带有舌下的、清晰的彩色照！）"
},
"outId": "2",
"returnType": 32
}
```
#### 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=32表示预判不是舌象。此时不建议再调用“舌诊接口”，因为仅仅会得出同样的错误提示 |
| 错误信息 | error | Object | 是 | 详见错误码列举 |
### 3、问诊问题
#### 原文示例
```
{
"inquiryQuestions": [
{
"answerOptions": "是,否",
"defaultOption": "否",
"mainPerformance": "怕冷，天凉时容易手脚发凉",
"questionContent": "请问您平时是否怕冷，或天凉时容易手脚发凉，穿衣较多？",
"questionIndex": 1
},
{
"answerOptions": "是,否",
"defaultOption": "否",
"mainPerformance": "面色、口唇淡白，指甲颜色浅淡",
"questionContent": "请问您平时是否面色、口唇淡白，或指甲颜色浅淡？",
"questionIndex": 2
}
],
"outId": "11",
"returnType": 0
}
```
#### 参数说明
基础参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=0表示是问诊问题 |
| 问题列表 | inquiryQuestions | Array | 是 | 详见问题列表参数 |
问题列表参数
- 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 问题序号 | questionIndex | Number | 是 | - |
| 问题内容 | questionContent | String | 是 | - |
| 问题选项 | answerOptions | String | 是 | 多个逗号隔开 |
| 默认问题选项 | defaultOption | String | 是 | 调用“问诊接口”接口时，如果用户没有选择问题选项，则使用此值 |
| 主要变现 | mainPerformance | String | 否 | 辅助字段，可不使用 |
- 使用说明
当接收到问诊问题时，请设计问诊页面，按问题描述、问题选项（单选）由用户选择。选择后将问诊结果提交至“问诊回答接口”，等待结果返回。
- 如果用户没有对某个问题回答，请使用defaultOption填入值，确保每个问题有答案。
### 4、最终结果
#### 原文示例
```
{
"outId": "12856269978664960",
"result": {
"constitutionCodes": "33",
"constitutionCurveSort": 33,
"constitutionDescribe": "",
"constitutionNames": "气虚痰湿",
"illProbability": {
"explanation": "气虚不能运化水湿，聚而生痰，常见头晕乏力、口中粘腻、胸闷痰多等表现，夏季降水量增多患病风险出现上升。",
"illProbabilities": [
{
"level": "中",
"name": "立春",
"probability": 38,
"tip": "是呼吸系统疾病和循环系统疾病的易发时期，注意预防外感证候，避免剧烈运动和情志过激，保护心脏"
},
{
"level": "中",
"name": "雨水",
"probability": 36,
"tip": "天气变化无常，高血压、心脏病、哮喘患者须多注意防护"
},
{
"level": "低",
"name": "惊蛰",
"probability": 33,
"tip": "气温回升，防范虫病，温度波动大，心脑血管疾病患者注意防寒保暖，情绪稳定，糖尿病患者注意监测和控制血糖"
},
{
"l
...[trunc]
```
#### 参数说明
基础参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=1表示是最终结果 |
| 结果 | result | Object | 是 | 详见结果参数 |
结果参数
<div styl