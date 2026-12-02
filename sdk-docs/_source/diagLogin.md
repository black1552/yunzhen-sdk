# 医生登录API
## 请求
### 地址
/api/doctor/login
### 方法
POST
### 请求头
| 参数 | 值 | 必填
| tenant-code | 由云诊科技提供 | 是
### 请求体参数
| 参数 | 描述 | 必填 | 备注
| clientId | 由云诊科技提供 | 是 | -
| clientSecret | 由云诊科技提供 | 是 | -
| ticket | AES加密的医生登录凭据 | 是 | -
医生登录凭据AES加密前原始JSON：
| 参数 | 类型 | 描述 | 必填 | 备注
| uid | string | 医生唯一标识 | 是 | 在HIS系统中的人员编码
| timestamp | number | 时间戳 | 是 | -
## 响应
### 参数
| 参数 | 类型 | 描述
| code | number | 状态码：0为成功，其他为失败
| msg | string | 信息
| data | object | 数据
| data.access_token | string | 授权令牌，建议缓存后使用，避免频繁请求
| data.token_type | string | 目前为bearer
| data.refresh_token | string | 暂未使用
| data.expires_in | string | 授权令牌有效期，单位为秒
| data.scope | string | 用户登录的作用域范围，目前为*
### 示例
[CODE] { "code": 0, "msg": "成功", "data": { "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOj...