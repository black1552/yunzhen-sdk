# 机构同步查询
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
| hosCode | string | 机构编码 | 是 | 为空则获取全部机构
| timestamp | number | 时间戳 | 是 | -
### 响应
请先使用AES加密后返回；原文格式如下：
| 参数 | 类型 | 描述
| success | boolean | 是否成功
| msg | string | 返回消息
| data | Array | 数据
| data.hosName | string | 机构名称
| data.hosCode | string | 机构编码
| data.state | number | 状态。0：停用；1：启用
## 示例
[CODE] { "success": true, "msg": "成功", "data": [ { hosName: "测试机构01", hosCode: "hc001", state: 1 }, { hosNa...