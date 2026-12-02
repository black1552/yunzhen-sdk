# 全部模块与接口覆盖矩阵

本文按官方文档左侧目录逐项核对，确认 SDK 覆盖范围。

## 一、API 接口集成方式

### 6.1 体质辨识 API —— 包 `physique`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 舌象预判 | POST | `/backend/interfacesvc/i/tongue/secret/task/pre` | `Service.Prejudge` |
| 体质接口 | POST | `/backend/interfacesvc/i/tongue/secret/task/do/simple` | `Service.Detect` |
| 结果回调 | POST | 第三方 `returnUrl` | `Service.ParseCallback` / `CallbackHandler` |

回调 `returnType`：31 预判合格、32 预判不合格、1 最终结果、2 错误。

### 6.2 中医辨识 v1 API —— 包 `health`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 舌象预判 | POST | `/backend/interfacesvc/i/tongue/secret/task/pre` | `Service.Prejudge` |
| 舌诊接口 | POST | `/backend/interfacesvc/i/tongue/secret/task/do` | `Service.Diagnose` |
| 问诊接口 | POST | `/backend/interfacesvc/i/tongue/secret/task/inquiryAnswer` | `Service.Inquiry` |
| 结果回调 | POST | 第三方 | `Service.ParseCallback` / `CallbackHandler` |

回调 `returnType`：31 / 32 / 0（问诊问题）/ 1（最终结果，含证型 `symptomName`）/ 2。

### 6.3 中医辨识 v2 API —— 包 `composite`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 舌面象预判 | POST | `/backend/interfacesvc/i/composite/task/pre` | `Service.Prejudge` |
| 确认提交 | POST | `/backend/interfacesvc/i/composite/task/do` | `Service.Confirm` |
| 问诊接口 | POST | `/backend/interfacesvc/i/composite/task/inquiryAnswer` | `Service.Inquiry` |
| 结果回调 | POST | 第三方 | `Service.ParseCallback` / `CallbackHandler` |

预判加密参数：`returnUrl`、`imageType`、5 个图片地址、`strictLevel`（0/5/10/100）。
确认加密参数：`userName`、`age`、`sex`、`height`、`weight`、`diseaseCode`、`requireInquiry`、`language`。

### 6.4 闻诊 API —— 包 `audio`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 闻诊检测 | POST | `/backend/interfacesvc/i/audio/task` | `Service.Task` |
| 结果回调 | POST | 第三方 | `Service.ParseCallback` / `CallbackHandler` |

表单文件字段：`kesou`、`langdu1`、`langdu2`；加密参数含 `returnUrl`、`age`、`sex`、`fileType`、`language`。
回调 `returnType`：100 最终结果（`kesheng` / `yusheng` 特征列表）、101 错误。

### 6.5 手诊 API —— 包 `hand`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 手象预判 | POST | `/backend/interfacesvc/i/hand/task/pre` | `Service.Prejudge` |
| 确认提交 | POST | `/backend/interfacesvc/i/hand/task/do` | `Service.Detect` |
| 结果回调 | POST | 第三方 | `Service.ParseCallback` / `CallbackHandler` |

表单文件字段：`leftZhangImg`、`leftMuzhiImg`、`leftSizhiImg`、`rightZhangImg`、`rightMuzhiImg`、`rightSizhiImg`。
回调 `returnType`：110 预判合法、111 预判不合法（按部位返回错误）、100 最终结果（`comResult.risk`）、101 错误。

## 二、舌面诊设备检测 API

### 7.x 设备令牌 —— 包 `device`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 获取数据查询 access_token | POST | `/backend/auth/user/pwd/signin` | `Service.Login` |

请求头固定 `Authorization: Basic Y2xvdWRhcHA6MTIzNDU2`，`loginName` / `loginPassword`（MD5）通过 URL 参数传递。

### 7.1 检测 PDF 报告检索 —— 包 `device`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| PDF 报告检索 | GET | `/backend/devicecheck/m/report/pdf` | `Service.PDFReports` |

参数：`phone`（必填）、`size`（1-10，默认 1）；返回 PDF 地址数组。

### 7.2 检测报告检索 —— 包 `device`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 检测报告检索 | GET | `/backend/devicecheck/m/report/query` | `Service.Query` |

参数：`phone`、`start`、`end`、`size`（1-20）；`start`/`end` 需同时指定且跨度 ≤ 30 天，
返回 `device`、`team`、`name`、`healthIndex`、`constitutionNames`、`pdf` 等字段。

## 三、中医AI辅助诊断系统集成

### 9.1 辅诊系统 API —— 包 `diagnosis`

| 接口 | 方法 | 路径 | SDK |
| --- | --- | --- | --- |
| 医生登录 | POST | `/api/doctor/login` | `Service.Login` |
| 新建病历 | POST | `/api/doctor/medicalRecord/create` | `Service.CreateRecord` |
| 查询诊断结果 | GET | `/api/doctor/medicalRecord/get` | `Service.GetRecord` |

统一请求头 `tenant-code`（云诊提供）；登录时 `ticket` 为 AES 加密的 `{uid, timestamp}`。

### 9.2 HIS 基础数据 API —— 包 `his`

该组接口由**对接方实现**、平台调用，SDK 提供服务端助手 `his.Server`：

| 接口 | 说明 | 请求模型 | SDK |
| --- | --- | --- | --- |
| 机构同步查询 | 平台拉取机构 | `HosRequest` | `Server.Handler[HosRequest]` |
| 科室同步查询 | 平台拉取科室 | `DeptRequest` | `Server.Handler[DeptRequest]` |
| 人员同步查询 | 平台拉取人员 | `EmpRequest` | `Server.Handler[EmpRequest]` |
| 药材同步查询 | 平台拉取药材 | `MedicineRequest` | `Server.Handler[MedicineRequest]` |
| 药材库存查询 | 平台查询库存 | `StockRequest` | `Server.Handler[StockRequest]` |

平台以表单 `data` 提交 AES 密文；对接方返回 AES 密文的 `{success, msg, data}`。

### 9.3 AES 加密 —— 包 `yunzhen`

| 规则 | SDK |
| --- | --- |
| AES / ECB / PKCS5Padding（Base64 输入输出） | `yunzhen.AESEncrypt` / `AESDecrypt` |
| 结构体加密/解密 | `yunzhen.EncryptJSON` / `DecryptJSON` |

## 四、中医AI辅助研究系统集成

### 10.1 舌诊结果回调 —— 包 `research`

| 接口 | 方法 | SDK |
| --- | --- | --- |
| 舌诊结果回调 | POST（平台调用第三方） | `Service.ParseTongue` / `TongueHandler` |

表单字段：`personCode`、`templateName`、`type`、`encryptData`；
原文含 `personName`、`constitutionNames`、`treatPlan`、`illProbability`、`feature` 等。

### 10.2 面诊结果回调 —— 包 `research`

| 接口 | 方法 | SDK |
| --- | --- | --- |
| 面诊结果回调 | POST（平台调用第三方） | `Service.ParseFace` / `FaceHandler` |

原文含 `faceFeature`、`result` 等字段。

## 五、覆盖结论

| 官方章节 | 覆盖状态 |
| --- | --- |
| 6.1 体质辨识 API | 已覆盖（预判 / 检测 / 回调） |
| 6.2 中医辨识 v1 API | 已覆盖（预判 / 舌诊 / 问诊 / 回调） |
| 6.3 中医辨识 v2 API | 已覆盖（预判 / 确认 / 问诊 / 回调） |
| 6.4 闻诊 API | 已覆盖（检测 / 回调） |
| 6.5 手诊 API | 已覆盖（预判 / 确认 / 回调） |
| 7.1 PDF 报告检索 | 已覆盖 |
| 7.2 检测报告检索 | 已覆盖 |
| 9.1 辅诊系统 API | 已覆盖（登录 / 建病历 / 查结果） |
| 9.2 HIS 基础数据 API | 已覆盖（5 个对接助手） |
| 9.3 AES 加密 | 已覆盖 |
| 10.1 舌诊结果回调 | 已覆盖 |
| 10.2 面诊结果回调 | 已覆盖 |
