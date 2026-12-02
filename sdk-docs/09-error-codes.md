# 错误码

## 1. Go 侧错误处理

所有非 0 业务码都会转换为 `*APIError`：

~~~go
if err := client.Prejudge(ctx, req); err != nil {
    var apiErr *yunzhen.APIError
    if errors.As(err, &apiErr) {
        switch apiErr.Code {
        case yunzhen.CodeOutIDExists:
            log.Println("单号重复，请更换 outId")
        case yunzhen.CodeTokenInvalid:
            _, _ = client.RefreshAccessToken(ctx)
        }
    }
    return err
}
~~~

快捷方法：`yunzhen.IsAPIError(err)`、`yunzhen.CodeOf(err)`。

## 2. 公共错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 1002001 | http 请求方法不支持 | 使用 POST |
| 1008997 | 参数异常 | 检查表单字段名与类型 |
| 1009999 | 系统内部错误，请联系管理员 | 联系云诊管理员 |
| 1200006 | 非可信任客户端程序 | 应用 ID 或应用密钥错误 |
| 1200007 | 用户不存在 | 点数充值对象用户不存在 |
| 1200009 | 应用已被禁用 | 联系云诊管理员 |
| 1200024 | 此应用不支持单点登录 | 检查应用类型 |
| 1200025 | 单点登录验签不通过 | 接口传参签名错误 |
| 1200033 | 应用不存在 | 确认 H5 接入应用参数 |
| 2500001 | 企业不存在 | 联系云诊管理员确认企业信息 |
| 2500003 | 接口不存在 | 检查请求路径 |
| 2500005 | 计费规则不存在 | 联系云诊管理员配置计费规则 |
| 2500007 | 企业账户余额不足 | 充值点数 |
| 2500020 | 企业账户点数不足 | 充值点数 |

## 3. API 接口错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 2609001 | 第三方单据唯一标识为空 | OutID 必填 |
| 2609002 | 第三方单据唯一标识已存在 | OutID 重复，换号或幂等返回 |
| 2609003 | 文件不存在 | ImageType=1 时必须上传 Images |
| 2609004 | 上传文件到 OSS 失败 | 稍后重试 |
| 2609015 | 解密错误，请确认 aeskey 正确 | 检查 AESKey |
| 2609017 | 验签错误，请确认开发者 rsa 私钥正确 | 检查 DevRSAPrivateKey 与签名算法 |
| 2609018 | 签名为空 | Signature 必填 |
| 2609019 | 加密数据为空 | EncryptData 必填 |
| 2609020 | 解密数据 json 解析出错 | 解密后必须是合法 JSON |
| 2609021 | 分析任务不存在 | 先调用预判 |
| 2609022 | 预分析任务不存在 | 先调用预判 |
| 2609023 | 问诊回答对应问诊不存在或已处理 | 检查问诊轮次 |
| 2609027 | 预分析任务尚未完成 | 等待预判回调 |
| 2609028 | 预分析任务不是成功状态 | 重新采集 |
| 2609042 | 检测类别不适用于当前 API | 检查 DiseaseCode |
| 2600063 | 检测类别不属于应用设置的疾病总分类 | 后台开通检测类别 |

## 4. 回调业务错误码（returnType=2 / 32）

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| -1 | 未知错误 | 联系管理员 |
| 201 | 图片过暗 | 使用清晰舌象图片 |
| 202 | 图片过亮 | 使用清晰舌象图片 |
| 203 | 图片不是舌头（请拍摄带有舌头的、清晰的彩色照！） | 重新拍摄 |
| 204 | 未提取到舌头（照片舌头不规范） | 重新拍摄 |
| 205 | 系统内部错误 | 常见原因是图片过小（300KB 以下） |
| 206 | 图片不是舌下（请拍摄带有舌下的、清晰的彩色照！） | 重新拍摄舌下 |
| 300 | 未分析出健康状态 | 换清晰图片，仍失败联系管理员 |

回调错误码可通过 `payload.Error.Code` 获取，见示例 [11-samples.md](./11-samples.md)。

## 5. Go 常量对照

| 常量 | 值 |
| --- | --- |
| `CodeOutIDEmpty` | 2609001 |
| `CodeOutIDExists` | 2609002 |
| `CodeFileNotFound` | 2609003 |
| `CodeAESDecryptFailed` | 2609015 |
| `CodeRSASignFailed` | 2609017 |
| `CodeSignatureEmpty` | 2609018 |
| `CodeEncryptDataEmpty` | 2609019 |
| `CodeDecryptJSONInvalid` | 2609020 |
| `CodeTokenInvalid` | 1200001 |

## 6. 本地错误

| 错误 | 触发场景 |
| --- | --- |
| `ErrSignatureMismatch` | 回调验签失败（公钥错误或数据被篡改） |
| `ErrEmptyEncryptData` | 回调缺少 `encryptData` |
| `ErrUnknownReturnType` | 回调 `returnType` 不在 1/2/31/32 内 |

其余为参数校验错误（如缺少 `OutID`、`ReturnURL`），返回中文 error。
