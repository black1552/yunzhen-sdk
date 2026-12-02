# 人员同步查询
## 请求
### 地址
由对接方提供
### 方法
POST
### 请求体参数
| 参数 | 描述 | 必填 | 备注
| data | AES加密的机构编码参数 | 是 | -
AES加密前原始JSON：
| 参数 | 类型 | 描述 | 必填 | 备注
| hosCode | string | 机构编码 | 是 | -
| timestamp | number | 时间戳 | 是 | -
### 响应
请先使用AES加密后返回；原文格式如下：
| 参数 | 类型 | 描述
| success | boolean | 是否成功
| msg | string | 返回消息
| data | Array | 数据
| data.hosCode | string | 机构编码
| data.deptCode | string | 科室编码
| data.empName | string | 人员姓名
| data.empCode | string | 人员编码
| data.sex | string | 人员性别。0：未知；1：男；2：女
| data.phone | string | 人员手机号
| data.state | number | 状态。0：停用；1：启用
## 示例
[CODE] { "success": true, "msg": "成功", "data": [ { hosCode: "hc001", deptCode: "dc001", empName: "张三", empC...