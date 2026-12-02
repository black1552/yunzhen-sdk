# 查询病历诊断结果API
## 请求
### 地址
/api/doctor/medicalRecord/get
### 方法
GET
### 请求头
| 参数 | 值 | 必填
| Authorization | Bearer {access_token} | 是
| tenant-code | 由云诊科技提供 | 是
### 请求URL参数
| 参数 | 类型 | 描述 | 必填 | 备注
| recordNumber | string | 病历号 | 是 | -
## 响应
### 参数
| 参数 | 类型 | 描述
| code | number | 状态码：0为成功，其他为失败
| msg | string | 信息
| data | object | 数据
| data.syncAction | string | ADD：添加；EDIT：修改；DISABLE：作废
| data.recordNumber | string | 病历号
| data.treatmentTime | string | 就诊时间
| data.conclusion | string | 诊断结论
| data.memberName | string | 就诊人姓名
| data.memberGender | string | 就诊人性别
| data.memberAge | number | 就诊人年龄
| data.memberHeight | double | 就诊人身高
| data.memberWeight | double | 就诊人体重
| data.memberIdNumber | string | 就诊人身份证号
| data.memberPhone | string | 就诊人手机号
| data.memberAddress | string | 就诊人住址
| data.memberComplaint | string | 主诉
| data.medicalHistory | string | 既往病史
| data.doctorName | string | 医生名称
| data.doctorCode | string | 医生编码
| data.doctorDeptName | string | 医生部门名称
| data.doctorDeptCode | string | 医生部门编码
| data.doctorHosName | string | 医生机构名称
| data.doctorHosCode | string | 医生机构编码
| data.exeDeptName | string | 执行部门名称
| data.exeDeptCode | string | 执行部门编码
| data.icdCode | string | 中医编码，GB21
| data.icdName | string | 中医名称
| data.prescriptions | array | 处方
处方prescription：
| 参数 | 类型 | 描述
| id | string | 处方id
| prescriptionName | string | 处方名称
| dosage | number | 剂量
| medicineUsageName | string | 煎法名称
| medicineUsageCode | string | 煎法编码
| frequencyName | string | 频次名称
| frequencyCode | string | 频次编码
| requirement | string | 特殊用法
| formula | string | 方解
| origin | string | 来源
| taboo | string | 禁忌
| medicines | array | 处方明细
处方明细medicine：
| 参数 | 类型 | 描述
| id | string | 药材id
| sort | number | 处方内排序
| mediName | string | 药材名称
| mediCode | string | 药材编码
| usage | string | 用法
| dosage | double | 用量
| dosageUnit | string | 用量单位
| quantity | double | 数量
| unit | string | 单位
| price | number | 单价
### 示例
[CODE] { "code": 0, "msg": "成功", "data": { "recordNumber": "R2024031314492484221", "conclusion": "心率失常,心阳不振...