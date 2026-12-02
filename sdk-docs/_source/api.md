# 体质接口
## 接口描述
- 此接口用于上传舌象检测。
- 此接口会立即响应上传成功与否；检测结果通过“结果回调”接口接收。
- 此接口调用需要先调用“舌象预判接口”。
## 接口说明
- 请求地址： https://www.ai-tongue.com/backend/interfacesvc/i/tongue/secret/task/do/simple
- 请求头：Authorization： Bearer {access_token}
Authorization 是请求头名称；
- Bearer {access_token} 是请求头的值；{access_token} 是授权令牌，通过获取企业应用access_token获取。
- 请求方式： POST
## 请求参数
使用form-data方式传参。
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 签名 | signature | String | 是 | 对outId进行RSA签名后得到的字符串。签名工具请参考“资源下载” |
| 年龄和性别加密数据 | encryptData | String | 否 | 原文格式：{"age":20, "sex":1, "diseaseCode":"C00.D00"} 然后使用aes算法对其加密得到的字符串，加密算法请参考“资源下载”。 |
encryptData原文参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 年龄 | age | Integer | 否 | 大于等于0 |
| 性别 | sex | Integer | 否 | 0：未知，1：男，2：女 |
| 检测类别编码 | diseaseCode | String | 否 | 默认值为C00.D00（体质与健康状态） 中医慢病、妇科病和儿童常见病的检测类别编码请参考 检测类别 |
## 请求示例
无
## 响应参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 错误码 | code | Number | 是 | code为0表示成功；code不为0表示错误 |
| 提示信息 | msg | String | 是 | code为0时，此字段是“成功” ；code不为0时，此字段是错误提示信息 |
| 数据 | data | Object | 否 | code为0时，此字段是数字，代表预计完成检测剩余秒数 ；code不为0时，此字段是空 |
## 响应示例
- 成功的例子
```json
{
"code": 0,
"data": 20,
"msg": "成功"
}
```
- 失败的例子
```json
{
"code": 2609002,
"msg": "第三方单据唯一标识已存在"
}
```