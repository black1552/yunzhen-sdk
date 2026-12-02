# 新建病历API
## 请求
### 地址
/api/doctor/medicalRecord/create
### 方法
POST
### 请求头
| 参数 | 值 | 必填
| Authorization | Bearer {access_token} | 是
| tenant-code | 由云诊科技提供 | 是
### 请求体参数
| 参数 | 类型 | 描述 | 必填 | 备注
| recordNumber | string | 病历号 | 否 | -
| lastRecordNumber | string | 上次病历号 | 否 | 创建为复诊病历时使用
| name | string | 就诊人姓名 | 是 | -
| phone | string | 就诊人手机号 | 是 | -
| gender | number | 就诊人性别 | 否 | 1男，2女
| age | number | 就诊人年龄 | 否 | -
| height | number | 就诊人身高 | 否 | -
| weight | number | 就诊人体重 | 否 | -
| idNumber | string | 就诊人身份证号 | 否 | -
| address | string | 就诊人详细地址 | 否 | -
| deptCode | string | his用户部门编码 | 否 | -
| deptName | string | his用户部门名称 | 否 | -
| memberComplaint | string | 主诉 | 否 | -
| medicalPresent | string | 现病史 | 否 | -
| medicalHistory | string | 既往史 | 否 | -
| medicalCheck | array | 辅助检查图片 | 否 | 同时支持图片Base64字符串和http/https地址： 1. 图片Base64：[&apos;imgBase64-1&apos;, &apos;imgBase64-2&apos;] 2. 图片URL：[&apos;imgURL-1&apos;, &apos;imgURL-2&apos;]
## 响应
### 参数
| 参数 | 类型 | 描述
| code | number | 状态码：0为成功，其他为失败
| msg | string | 信息
| data | object | 数据
| data.recordNumber | string | 病历号
| data.pageUrl | string | 中医AI辅助诊断系统病情诊断页面URL
### 示例
[CODE] { "code": 0, "msg": "成功", "data": { "recordNumber": "R2024031314492484221", "pageUrl": "https://tcm....