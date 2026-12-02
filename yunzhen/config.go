package yunzhen

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// ConfigKey 是项目主配置中 SDK 使用的配置段名称。
const ConfigKey = "yunzhen"

// ConfigFromSource 从「项目主配置」中提取 SDK 配置。
//
// 支持三种来源：
//
//   - map[string]any：项目已加载的主配置（如 viper / koanf / json 解析结果）；
//   - []byte：项目主配置文件的原始内容（YAML 或 JSON）；
//   - Config：直接使用现有配置（仍会叠加环境变量覆盖）。
//
// 若主配置中存在 yunzhen / yunzhen_sdk / sdk.yunzhen 段，则取该段；
// 否则直接读取顶层字段，便于极简项目平铺配置。
//
// 环境变量 YUNZHEN_* 始终覆盖文件中的同名项，便于容器化与 CI 注入密钥。
//
// 示例：
//
//	// app.yaml（项目主配置，SDK 只读取其中的 yunzhen 段）
//	// server:
//	//   port: 8080
//	// yunzhen:
//	//   dev_id: your_devid
//	//   dev_secret: your_devsecret
//	//   aes_key: your_aesKey
//	//   timeout: 30s
//
//	data, _ := os.ReadFile("app.yaml")
//	cfg, err := yunzhen.ConfigFromSource(data)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	client, err := yunzhen.NewClient(cfg)
func ConfigFromSource(src any) (Config, error) {
	var cfg Config
	switch v := src.(type) {
	case Config:
		cfg = v
	case map[string]any:
		parsed, err := ConfigFromMap(v)
		if err != nil {
			return Config{}, err
		}
		cfg = parsed
	case []byte:
		parsed, err := ConfigFromBytes(v)
		if err != nil {
			return Config{}, err
		}
		cfg = parsed
	default:
		return Config{}, fmt.Errorf("yunzhen: 不支持的配置来源类型 %T（支持 Config、map[string]any、[]byte）", src)
	}
	cfg.applyEnv()
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// ConfigFromMap 从已加载的配置映射中提取 yunzhen 段。
//
// 示例：
//
//	app := map[string]any{
//	    "server":  map[string]any{"port": 8080},
//	    "yunzhen": map[string]any{"dev_id": "id", "dev_secret": "secret"},
//	}
//	cfg, err := yunzhen.ConfigFromMap(app)
func ConfigFromMap(m map[string]any) (Config, error) {
	if m == nil {
		return Config{}, errors.New("yunzhen: 配置映射为空")
	}
	section := pickSection(m)
	cfg := Config{
		BaseURL:          lookupString(section, "base_url"),
		DevID:            lookupString(section, "dev_id"),
		DevSecret:        lookupString(section, "dev_secret"),
		DevRSAPrivateKey: lookupString(section, "dev_rsa_private_key"),
		RSAPublicKey:     lookupString(section, "rsa_public_key"),
		AESKey:           lookupString(section, "aes_key"),
		UserAgent:        lookupString(section, "user_agent"),
	}
	if raw := lookupString(section, "timeout"); raw != "" {
		d, err := parseTimeout(raw)
		if err != nil {
			return Config{}, err
		}
		cfg.Timeout = d
	}
	return cfg, nil
}

// ConfigFromBytes 解析项目主配置文件内容（YAML 或 JSON，JSON 是 YAML 子集）。
//
// 示例：
//
//	cfg, err := yunzhen.ConfigFromBytes(rawYAML)
//	if err != nil {
//	    log.Fatal(err)
//	}
func ConfigFromBytes(data []byte) (Config, error) {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("yunzhen: 解析主配置失败: %w", err)
	}
	return ConfigFromMap(raw)
}

// LoadMainConfig 读取项目主配置文件并提取 yunzhen 段。
//
// 支持 .yaml/.yml/.json 与 .env 风格键值文件；无需为 SDK 单独建配置文件。
//
// 示例：
//
//	cfg, err := yunzhen.LoadMainConfig("./configs/app.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	client, err := yunzhen.NewClient(cfg)
func LoadMainConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("yunzhen: 读取主配置 %s 失败: %w", path, err)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".env", "", ".conf", ".ini":
		return configFromEnvBytes(data)
	default:
		return ConfigFromBytes(data)
	}
}

// NewClientFromSource 从项目主配置直接创建客户端。
//
// 示例：
//
//	appCfg, _ := loadYourAppConfig("./configs/app.yaml")
//	client, err := yunzhen.NewClientFromSource(appCfg)
func NewClientFromSource(src any) (*Client, error) {
	cfg, err := ConfigFromSource(src)
	if err != nil {
		return nil, err
	}
	return NewClient(cfg)
}

// NewClientFromConfigFile 读取项目主配置文件并创建客户端。
//
// 项目只需维护一份主配置（如 configs/app.yaml），SDK 从中读取 yunzhen 段，
// 环境变量 YUNZHEN_* 优先。
//
// 示例：
//
//	client, err := yunzhen.NewClientFromConfigFile("./configs/app.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
func NewClientFromConfigFile(path string) (*Client, error) {
	cfg, err := LoadMainConfig(path)
	if err != nil {
		return nil, err
	}
	return NewClient(cfg)
}

// 环境变量名，优先级高于主配置文件。
const (
	EnvBaseURL          = "YUNZHEN_BASE_URL"
	EnvDevID            = "YUNZHEN_DEV_ID"
	EnvDevSecret        = "YUNZHEN_DEV_SECRET"
	EnvDevRSAPrivateKey = "YUNZHEN_DEV_RSA_PRIVATE_KEY"
	EnvRSAPublicKey     = "YUNZHEN_RSA_PUBLIC_KEY"
	EnvAESKey           = "YUNZHEN_AES_KEY"
	EnvTimeout          = "YUNZHEN_TIMEOUT"
	EnvUserAgent        = "YUNZHEN_USER_AGENT"
)

func (c *Config) applyEnv() {
	override := func(dst *string, key string) {
		if v := os.Getenv(key); v != "" {
			*dst = v
		}
	}
	override(&c.BaseURL, EnvBaseURL)
	override(&c.DevID, EnvDevID)
	override(&c.DevSecret, EnvDevSecret)
	override(&c.DevRSAPrivateKey, EnvDevRSAPrivateKey)
	override(&c.RSAPublicKey, EnvRSAPublicKey)
	override(&c.AESKey, EnvAESKey)
	override(&c.UserAgent, EnvUserAgent)
	if v := os.Getenv(EnvTimeout); v != "" {
		if d, err := parseTimeout(v); err == nil {
			c.Timeout = d
		}
	}
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.DevID) == "" {
		return errors.New("yunzhen: 配置缺少 dev_id（主配置 yunzhen.dev_id 或环境变量 YUNZHEN_DEV_ID）")
	}
	if strings.TrimSpace(c.DevSecret) == "" {
		return errors.New("yunzhen: 配置缺少 dev_secret（主配置 yunzhen.dev_secret 或环境变量 YUNZHEN_DEV_SECRET）")
	}
	return nil
}

func pickSection(m map[string]any) map[string]any {
	for _, key := range []string{"yunzhen", "yunzhen_sdk", "yun_zhen"} {
		if v, ok := lookupAny(m, key); ok {
			if sub, ok := v.(map[string]any); ok {
				return sub
			}
		}
	}
	if v, ok := lookupAny(m, "sdk"); ok {
		if sub, ok := v.(map[string]any); ok {
			for _, key := range []string{"yunzhen", "yunzhen_sdk"} {
				if inner, ok := lookupAny(sub, key); ok {
					if leaf, ok := inner.(map[string]any); ok {
						return leaf
					}
				}
			}
		}
	}
	return m
}

func lookupAny(m map[string]any, name string) (any, bool) {
	target := compactKey(name)
	for k, v := range m {
		if compactKey(k) == target {
			return v, true
		}
	}
	return nil, false
}

func lookupString(m map[string]any, name string) string {
	v, ok := lookupAny(m, name)
	if !ok {
		return ""
	}
	return toString(v)
}

func compactKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 97 && r <= 122) || (r >= 48 && r <= 57) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func toString(v any) string {
	switch x := v.(type) {
	case string:
		return expandEnv(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", x)
	}
}

func expandEnv(s string) string {
	if !strings.Contains(s, "$") {
		return s
	}
	return os.ExpandEnv(s)
}

func parseTimeout(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	if d, err := time.ParseDuration(raw); err == nil {
		return d, nil
	}
	if n, err := strconv.Atoi(raw); err == nil {
		return time.Duration(n) * time.Second, nil
	}
	return 0, fmt.Errorf("yunzhen: timeout 格式非法 %q（支持 30s / 1m 或秒数）", raw)
}

// configFromEnvBytes 解析 .env 风格的主配置文件。
func configFromEnvBytes(data []byte) (Config, error) {
	values := map[string]any{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		eq := strings.Index(line, "=")
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		val = strings.Trim(val, "\"'")
		key = strings.TrimPrefix(key, "YUNZHEN_")
		key = strings.TrimPrefix(key, "yunzhen_")
		values[strings.ToLower(key)] = val
	}
	return ConfigFromMap(values)
}
