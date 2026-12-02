# 获取企业应用access_token
## 接口描述
第三方用户可通过调用开放平台提供的API获取舌象特征、进行体质辨识以及健康状态辨识，因为涉及数据隐私，所以在使用前必须获得授权。
## 接入流程
- 注册为开放平台用户；
- 提交企业信息认证，等待平台审核通过；
- 新建API应用或H5应用，获取应用devid和devsecret；
- 通过验证授权接口，获取access_token；
- 使用access_token进行后续接口调用。
## 获取access_token接口
### 请求地址
https://www.ai-tongue.com/backend/auth/invoker/pwd/signin
### 请求方法
POST
### 传参形式
form-data
### 请求示例
- Postman导出的请求示例如下，您也可以导入Postman后查看
```json
{
"info": {
"_postman_id": "30ed5c93-452f-4759-b830-b19f8b8d9f02",
"name": "Demo_获取access_token",
"schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
},
"item": [
{
"name": "获取企业应用 access_token",
"request": {
"auth": {
"type": "noauth"
},
"method": "POST",
"header": [],
"body": {
"mode": "formdata",
"formdata": [
{
"key": "devid",
"value": "your_devid",
"type": "text"
},
{
"key": "devsecret",
"value": "your_devsecret",
"type": "text"
}
]
},
"url": {
"raw": "https://www.ai-tongue.com/backend/auth/invoker/pwd/signin",
"protocol": "https",
"host": [
"ai-tongue",
"com"
],
"path": [
"backend",
"auth",
"invoker",
... [truncated]
```
### 请求参数
| 参数 | 格式 | 是否必须 | 含义 |
| devid | String | 必须 | 应用ID |
| devsecret | String | 必须 | 应用密钥 |
### 响应示例
```json
{
"code": 0,
"msg": "成功",
"data": {
"access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2MTY1NzMxMzYsInVzZXJfbmFtZSI6InRlc3RBcHAiLCJqdGkiOiIzYWJjOTFlNy0yNGRlLTRlYzYtYjMzOS1kYzM1ODA3NDUwMjkiLCJjbGllbnRfaWQiOiJ0ZXN0QXBwIiwic2NvcGUiOlsiKiJdfQ.WIGQU2QglKm4iytJUmxjyq9rM7l86SOzW4rTqgpv1mg",
"token_type": "bearer",
"refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2MTY1NzMxMzYsInVzZXJfbmFtZSI6InRlc3RBcHAiLCJqdGkiOiI0MzI1NzVkMy0yMzQ3LTQxNTUtODNkZS1lNjhmNzI3Yjg5MWQiLCJjbGllbnRfaWQiOiJ0ZXN0QXBwIiwic2NvcGUiOlsiKiJdLCJhdGkiOiIzYWJjOTFlNy0yNGRlLTRlYzYtYjMzOS1kYzM1ODA3NDUwMjkifQ.Un7PgSYMjWhV_0Ju6V9P2GX7rymnXYOAXNij4FgCld4",
"expires_in": 1799,
"scope": "*",
"jti": "3abc91e7-24de-4ec6-b339-dc3580745029"
}
}
```
### 响应参数
| 参数 | 格式 | 描述 |
| code | Number | 0成功，其他为失败 |
| msg | String | 响应结果描述 |
| data | Object | 响应数据 |
| data.access_token | String | 授权访问token |
| data.token_type | String | 目前为bearer |
| data.refresh_token | String | 刷新token |
| data.expires_in | Number | token有效期，单位为秒 |
| data.scope | String | 用户登陆的作用域范围，目前为* |
### 错误码说明
错误码详细信息请参见：错误码
## access_token的使用
在需要鉴权的接口调用时，HTTP请求头中添加:
```json
Authorization ：Bearer access_token
```