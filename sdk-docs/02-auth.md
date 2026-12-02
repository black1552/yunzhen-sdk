# 鉴权：获取企业应用 access_token

## 接口描述

第三方用户可通过开放平台 API 获取舌象特征、进行体质辨识以及健康状态辨识。因为涉及数据隐私，使用前**必须获得授权**。

## 接入流程

1. 注册为开放平台用户；
2. 提交企业信息认证，等待平台审核通过；
3. 新建 API 应用或 H5 应用，获取应用 `devid` 和 `devsecret`；
4. 通过验证授权接口，获取 `access_token`；
5. 使用 `access_token` 进行后续接口调用。

## 请求

| 项目 | 值 |
| --- | --- |
| 请求地址 | `https://www.ai-tongue.com/backend/auth/invoker/pwd/signin` |
| 请求方法 | `POST` |
| 传参形式 | `form-data` |
| 请求头 | 无（无需鉴权） |

### 请求参数

| 参数 | 格式 | 是否必须 | 含义 |
| --- | --- | --- | --- |
| `devid` | String | 必须 | 应用 ID |
| `devsecret` | String | 必须 | 应用密钥 |

## Go 调用

~~~go
// 方式一：直接获取（不走缓存）
data, err := client.Login(ctx)
if err != nil {
	log.Fatal(err)
}
fmt.Println(data.AccessToken, data.ExpiresIn)

// 方式二：带缓存的令牌（业务接口内部自动调用）
token, err := client.AccessToken(ctx)
~~~

## 响应

~~~go
// AccessTokenData 与平台响应字段一一对应
type AccessTokenData struct {
	AccessToken  string `json:"access_token"` // 授权访问 token
	TokenType    string `json:"token_type"`   // 目前为 bearer
	RefreshToken string `json:"refresh_token"`// 刷新 token
	ExpiresIn    int    `json:"expires_in"`   // 有效期（秒）
	Scope        string `json:"scope"`        // 目前为 *
	JTI          string `json:"jti"`          // token 唯一标识
}
~~~

响应示例：

~~~json
{
  "code": 0,
  "msg": "成功",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "bearer",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 1799,
    "scope": "*",
    "jti": "3abc91e7-24de-4ec6-b339-dc3580745029"
  }
}
~~~

## access_token 的使用

需要鉴权的接口在 HTTP 请求头中增加：

~~~http
Authorization: Bearer {access_token}
~~~

SDK 已自动附加该请求头，调用方无需关心。

## 令牌缓存策略

| 项 | SDK 行为 |
| --- | --- |
| 缓存位置 | `Client` 内部字段，带 `sync.Mutex` 保护 |
| 过期时间 | `now + expires_in - 60s`（默认 1799 秒，提前 60 秒刷新） |
| 并发 | 多 goroutine 首次调用只触发一次鉴权 |
| 强制刷新 | `client.RefreshAccessToken(ctx)` |
| 多实例部署 | 每个进程各自缓存；如需共享可在外层做分布式令牌池 |

## 安全建议

- `devsecret`、`devRsaPrivateKey`、`aesKey` 只保存在服务端，不下发到浏览器或小程序；
- 建议通过密钥管理服务或容器 Secret 注入环境变量，配合 `NewClientFromEnv()` 使用；
- 令牌出现在日志中时应打码。
