# 舌象预判接口
## 接口描述
- 此接口用于预判舌象是否合格。建议预判舌象是合格时，再去调用“舌诊接口”接口。
- 此接口会立即响应上传成功与否；预判结果通过“结果回调”接口接收。
## 接口说明
- 请求地址： https://www.ai-tongue.com/backend/interfacesvc/i/tongue/secret/task/pre
- 请求头：Authorization： Bearer {access_token}
Authorization 是请求头名称；
- Bearer {access_token} 是请求头的值；{access_token} 是授权令牌，通过获取企业应用access_token获取。
- 请求方式： POST
## 请求参数
- 使用form-data方式传参。
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识。如果同时需要舌诊和面诊，那么请将当前值和面诊outId保持一致 |
| 签名 | signature | String | 是 | 对outId进行RSA签名后得到的字符串。签名工具请参考“资源下载” |
| 舌面/舌下图片类型 | imageType | Number | 否 | 1：文件对象 2：网络图片地址，支持http/https 默认是1 |
| 舌面图片 | images | File | 否 | imageType=1时必传 |
| 舌下图片 | backImages | File | 否 | imageType=1时有效 |
| 舌面图片 | imageUrl | String | 否 | imageType=2时必传 |
| 舌下图片 | backImageUrl | String | 否 | imageType=2时有效 |
| 检测结果接收地址 | returnUrl | String | 是 | 支持http/https，需要互联网访问 |
## 请求示例
- Postman导出的请求示例如下，您也可以导入Postman后查看
```json
{
"info": {
"_postman_id": "0487766a-0f83-4f7a-af8a-308581068c98",
"name": "Demo_舌象预判接口",
"schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
},
"item": [
{
"name": "舌象预判接口",
"request": {
"auth": {
"type": "bearer",
"bearer": [
{
"key": "token",
"value": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2MTgyMTUxMDMsInVzZXJfbmFtZSI6InRlc3RBcHAiLCJqdGkiOiJlMDFjN2Y1Mi1kNDdlLTQ0ZjktYmVjYi1hNWIxMTg3NjJjZjAiLCJjbGllbnRfaWQiOiJ0ZXN0QXBwIiwic2NvcGUiOlsiKiJdfQ.awzQc-PyA-S6OQ1Oz4rP4fZAC5fRxI8sPpKtFHW2PeA",
"type": "string"
}
]
},
"method": "POST",
"header": [],
"body": {
"mode": "formdata",
"formdata": [
{
"key": "images",
"type": "file",
"src": "/C:/Users/admin/Desktop/c868f2b0-34b6-45de-900e-f70d5ec84396.png"
},
{
"key": "outId",
"value": "100",
"ty
... [truncated]
```
## 响应参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 错误码 | code | Number | 是 | code为0表示成功；code不为0表示错误 |
| 提示信息 | msg | String | 是 | code为0时，此字段是“成功”；code不为0时，此字段是错误提示信息 |
| 数据 | data | Object | 否 | {} 或 [] |
## 响应示例
- 成功的例子
```json
{
"code": 0,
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