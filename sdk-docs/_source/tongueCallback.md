# 舌诊结果回调
## 接口描述
- 此接口由第三方提供，用于接收平台返回的结果数据。
- 一般来说，平台返回给第三方数据时每隔2秒通知一次，共计通知3次，直到响应SUCCESS则不再通知。
## 接口说明
- 请求地址： 第三方提供
- 请求头：无
- 请求方式： POST
## 请求参数
- 使用form-data方式传参。
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 就诊卡号 | personCode | String | 是 |  |
| 采集名称 | templateName | String | 是 |  |
| 采集类型 | type | String | 是 |  |
| 结果加密数据 | encryptData | String | 是 | 密钥在开通接口后由云诊提供。详见AES 加密 |
- encryptData对应原文中字段各个值的含义如下表：
| 参数名 | 变量 | 类型 | 描述 |
| 姓名 | personName | String |  |  |
| 就诊卡号/门诊号 | personCode | String |  |
| 性别 | personSex | String |  |
| 年龄 | personAge | String |  |
| 身份证 | personIdCardCode | String |  |
| 联系方式 | personPhone | String |  |
| 诊断结果 | diagnosticResult | String |  |
| 随机码 | randomCode | String |  |
| 体质 | constitutionNames | String |  |
| 调理方案 | treatPlan | String |  |
| 节气风险 | illProbability | String |  |
| 特征 | feature | String |
## encryptData原文示例
```
{
"personName": "张三",
"personCode": "11222",
"personSex": "男",
"personAge": "12",
"personIdCardCode": "341212198901020103",
"personPhone": "15600000000",
"diagnosticResult": "",
"randomCode": "12345",
"treatPlan": "[{\"recuperates\":[{\"message\":\"①情志调摄\",\"items\":[]},{\"message\":\"要保持快乐平稳的心情，克服浮躁情绪，适合听节奏欢快、流畅抒情的音乐。\",\"items\":[]},{\"message\":\"②起居调摄\",\"items\":[]},{\"message\":\"提倡劳逸结合，不要过度劳动，以免损伤正气。居室宜温暖舒适，不宜在阴暗、寒冷的环境中长期工作和生活。宜在阳光充足的时候进行户外活动，避免长时间打麻将、久坐、看电视等，衣着宜宽松，注意保暖。\",\"items\":[]}],\"drug_health_care\":[{\"message\":\"①常用补气类中药单品：人参、党参、西洋参、黄芪、太子参、山药、扁豆、大枣、甘草、饴糖、黄精
... [truncated]
```