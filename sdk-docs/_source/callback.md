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
### 3、最终结果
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
"level": "低",
"name": "春分",
"probability": 33,
"tip": "天气转暖，精神情志病多发，注意调摄情志，疏肝解郁，同时要注意用眼卫生，心脑血管疾病患者加强防护"
},
{
"level": "中",
"name": "清明",
"probability": 37,
"tip": "晴朗，多风，宜养肝护肝，避免空气中花粉、柳絮等引起过敏性疾患。心脑血管病高发，注意防护"
},
{
"level": "中",
"name": "谷雨",
"probability": 39,
"tip": "降水增多，预防湿邪侵袭肌肉关节。过敏体质避免与花粉等过敏原接触。气温上升，避免肝火妄动"
},
{
"level": "中",
"name": "立夏",
"probability": 37,
"tip": "炎暑将临，重视精神的调养，加强对心脏的保养，注意预防甲状腺疾
... [truncated]
```
#### 参数说明
基础参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=1表示是最终结果 |
| 结果 | result | Object | 是 | 详见结果参数 |
结果参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 体质编码 | constitutionCodes | String | 是 | - |
| 体质 | constitutionNames | String | 是 | - |
| 体质曲线排序 | constitutionCurveSort | Integer | 是 | - |
| 体质描述 | constitutionDescribe | String | 否 | - |
| 单一体质编码 | singleConfig | String | 是 | 逗号隔开，用来描述体质（constitutionNames）由哪些简单体质复合而形成的 |
| 单一体质名称 | singleConfigName | String | 是 | 逗号隔开，用来描述体质（constitutionNames）由哪些简单体质复合而形成的 |
| 健康指导方案 | treatPlanJson | String | 是 | 它是JSON数据，详见健康指导方案参数 |
| 舌象特征分析 | feature | String | 否 | - |
| 24节气患病率 | illProbability | Object | 否 | 属性详见24节气患病率 |
24节气患病率
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 患病评分 | scope | Double | 是 | - |
| 提示语 | tip | String | 否 | - |
| 说明 | explanation | String | 否 | - |
| 节气患病率配置 | illProbabilities | Array | 否 | 属性详见节气患病率配置参数 |
节气患病率配置参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 节气名称 | name | String | 否 | - |
| 节气患病率 | probability | Integer | 否 | - |
| 养生提示提示 | tip | String | 否 | - |
| 节气患病概率等级 | level | String | 否 | - |
健康指导方案参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 诊断结果 | diagnostic_results | String | 是 | - |
| 运动保健 | sports_health_care | Array | 否 | 下面是描述子项的字段含义： 1、message： 描述 2、items： 例子 3、items#name: 例子名称 4、items#photo： 例子图片 5、items#desc： 例子描述 下面的字段子项的字段含义相同，不再描述 |
| 饮食调养 | diet_rehabilitation | Array | 否 | - |
饮食调养
diet_rehabilitation_v2022
Object
否
2022年新增字段；“饮食&#x8C03