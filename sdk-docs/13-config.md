# 配置：从项目主配置初始化 SDK

SDK **不要求单独的配置文件**，而是读取项目主配置里名为 `yunzhen` 的段，与业务配置共用同一份文件。

## 1. 主配置示例

~~~yaml
# configs/app.yaml
server:
  port: 8080

database:
  dsn: user:pass@tcp(127.0.0.1:3306)/demo

yunzhen:
  base_url: https://www.ai-tongue.com
  dev_id: ${YUNZHEN_DEV_ID}
  dev_secret: ${YUNZHEN_DEV_SECRET}
  dev_rsa_private_key: ${YUNZHEN_DEV_RSA_PRIVATE_KEY}
  rsa_public_key: ${YUNZHEN_RSA_PUBLIC_KEY}
  aes_key: ${YUNZHEN_AES_KEY}
  timeout: 30s
  user_agent: demo-app/1.0
~~~

## 2. 三种初始化方式

### 方式一：读取项目主配置文件（最常用）

~~~go
client, err := yunzhen.NewClientFromConfigFile("./configs/app.yaml")
if err != nil {
    log.Fatal(err)
}
~~~

支持 `.yaml` / `.yml` / `.json`，以及 `.env` / `.conf` / `.ini` 键值格式。

### 方式二：复用项目已加载的配置

如果项目已用 viper、koanf、json 等加载过配置，无需重复读文件：

~~~go
// appCfg 为 map[string]any，SDK 会自动定位 yunzhen 段
client, err := yunzhen.NewClientFromSource(appCfg)

// 或者先取出 Config 再创建客户端
cfg, err := yunzhen.ConfigFromSource(appCfg)
client, err = yunzhen.NewClient(cfg)
~~~

也可以直接传原始字节：

~~~go
raw, _ := os.ReadFile("./configs/app.yaml")
client, err := yunzhen.NewClientFromSource(raw)
~~~

### 方式三：只使用环境变量

~~~go
client, err := yunzhen.NewClientFromEnv()
~~~

## 3. 配置项

| 配置项 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `base_url` | string | `https://www.ai-tongue.com` | 服务域名 |
| `dev_id` | string | — | 应用 ID（必填） |
| `dev_secret` | string | — | 应用密钥（必填） |
| `dev_rsa_private_key` | string | — | Base64(PKCS#8) 或 PEM |
| `rsa_public_key` | string | — | Base64(X.509) 或 PEM |
| `aes_key` | string | — | Base64，16/24/32 字节 |
| `timeout` | string | `30s` | `30s`、`1m` 或秒数 `30` |
| `user_agent` | string | `yunzhen-go-sdk/1.0` | HTTP UA |

字段名大小写、下划线、连字符均可：`dev_id`、`devID`、`devId`、`dev-id` 等价。

## 4. 配置段与优先级

支持的段名（按顺序匹配）：

1. `yunzhen`
2. `yunzhen_sdk`
3. `sdk.yunzhen`（嵌套在 `sdk` 下）
4. 都没有时读取顶层字段（极简项目）

优先级：**环境变量 `YUNZHEN_*` > 主配置文件 > 默认值**。

~~~text
YUNZHEN_BASE_URL / YUNZHEN_DEV_ID / YUNZHEN_DEV_SECRET
YUNZHEN_DEV_RSA_PRIVATE_KEY / YUNZHEN_RSA_PUBLIC_KEY / YUNZHEN_AES_KEY
YUNZHEN_TIMEOUT / YUNZHEN_USER_AGENT
~~~

> 生产环境推荐在配置文件中写 `${YUNZHEN_AES_KEY}` 等占位符，实际密钥由环境注入。

## 5. 使用 .env 风格主配置

~~~bash
# configs/app.env
APP_PORT=8080
YUNZHEN_DEV_ID=your_devid
YUNZHEN_DEV_SECRET=your_devsecret
YUNZHEN_TIMEOUT=15
~~~

~~~go
client, err := yunzhen.NewClientFromConfigFile("./configs/app.env")
~~~

## 6. 结构体配置

若项目使用强类型配置结构，直接嵌入 `yunzhen.Config` 即可：

~~~go
type AppConfig struct {
    Server  ServerConfig   `yaml:"server"`
    Yunzhen yunzhen.Config `yaml:"yunzhen"`
}

var app AppConfig
yaml.Unmarshal(raw, &app)
client, err := yunzhen.NewClient(app.Yunzhen)
~~~

## 7. 校验与报错

- 缺少 `dev_id`：`yunzhen: 配置缺少 dev_id（主配置 yunzhen.dev_id 或环境变量 YUNZHEN_DEV_ID）`
- 缺少 `dev_secret`：`yunzhen: 配置缺少 dev_secret（...）`
- `timeout` 非法：`yunzhen: timeout 格式非法 ...`

`LoadMainConfig` 只解析不校验，`NewClientFromSource` / `NewClientFromConfigFile` 会做校验。
