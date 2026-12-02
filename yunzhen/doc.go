// Package yunzhen 是云诊科技开放平台 Go SDK 的公共内核。
//
// 官方文档：https://www.ai-tongue.com/doc_n4t9r9w8/
//
// 本包只提供与具体业务无关的能力：
//
//   - 客户端与鉴权：NewClient、Client.Login、Client.AccessToken
//   - HTTP 提交：Client.PostForm、Client.PostMultipart、Client.Get
//   - 加解密：SignRSAMD5、VerifyRSAMD5、AESEncrypt、AESDecrypt
//   - 回调基础设施：CallbackFromRequest、VerifyCallback、DecryptCallback、WriteCallbackSuccess
//
// 具体业务按官方文档分类拆分为子包：
//
//   - physique   6.1 体质辨识 API
//   - health     6.2 中医辨识 v1 API
//   - composite  6.3 中医辨识 v2 API
//   - audio      6.4 闻诊 API
//   - hand       6.5 手诊 API
//   - device     7.x 舌面诊设备检测 API
//   - diagnosis  9.1 中医AI辅助诊断系统（辅诊）API
//   - his        9.2 HIS 基础数据 API
//   - research   10.x 中医AI辅助研究系统（舌诊/面诊结果回调）
package yunzhen
