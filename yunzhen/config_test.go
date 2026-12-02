package yunzhen

import (
	"testing"
	"time"
)

func TestConfigFromYAMLBytes(t *testing.T) {
	raw := []byte(`
server:
  port: 8080
yunzhen:
  base_url: https://example.com
  dev_id: id-1
  dev_secret: secret-1
  aes_key: aes-1
  timeout: 45s
`)
	cfg, err := ConfigFromBytes(raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.DevID != "id-1" || cfg.DevSecret != "secret-1" || cfg.AESKey != "aes-1" {
		t.Fatalf("字段解析异常: %+v", cfg)
	}
	if cfg.BaseURL != "https://example.com" {
		t.Fatalf("base_url 异常: %s", cfg.BaseURL)
	}
	if cfg.Timeout != 45*time.Second {
		t.Fatalf("timeout 异常: %v", cfg.Timeout)
	}
}

func TestConfigFromMapNestedSDK(t *testing.T) {
	app := map[string]any{
		"server": map[string]any{"port": 8080},
		"sdk": map[string]any{
			"yunzhen": map[string]any{"devID": "id-2", "devSecret": "secret-2"},
		},
	}
	cfg, err := ConfigFromMap(app)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.DevID != "id-2" || cfg.DevSecret != "secret-2" {
		t.Fatalf("嵌套段解析异常: %+v", cfg)
	}
}

func TestConfigFlatKeys(t *testing.T) {
	cfg, err := ConfigFromMap(map[string]any{"devid": "id-3", "devsecret": "secret-3", "aesKey": "aes-3"})
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.DevID != "id-3" || cfg.DevSecret != "secret-3" || cfg.AESKey != "aes-3" {
		t.Fatalf("平铺字段解析异常: %+v", cfg)
	}
}

func TestLoadMainConfigYAML(t *testing.T) {
	cfg, err := LoadMainConfig("testdata/app.yaml")
	if err != nil {
		t.Fatalf("读取主配置失败: %v", err)
	}
	if cfg.DevID != "yaml_dev_id" || cfg.UserAgent != "demo-agent/1.0" {
		t.Fatalf("字段异常: %+v", cfg)
	}
	if cfg.Timeout != 45*time.Second {
		t.Fatalf("timeout 异常: %v", cfg.Timeout)
	}
}

func TestLoadMainConfigEnv(t *testing.T) {
	cfg, err := LoadMainConfig("testdata/app.env")
	if err != nil {
		t.Fatalf("读取 env 主配置失败: %v", err)
	}
	if cfg.DevID != "env_dev_id" || cfg.BaseURL != "https://test.ai-tongue.com" {
		t.Fatalf("字段异常: %+v", cfg)
	}
	if cfg.AESKey != "env_aes_key" {
		t.Fatalf("引号未剥离: %q", cfg.AESKey)
	}
	if cfg.Timeout != 15*time.Second {
		t.Fatalf("秒数 timeout 解析异常: %v", cfg.Timeout)
	}
}

func TestNewClientFromConfigFile(t *testing.T) {
	client, err := NewClientFromConfigFile("testdata/app.yaml")
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	if client.Config().DevID != "yaml_dev_id" {
		t.Fatalf("客户端配置异常: %+v", client.Config())
	}
}

func TestEnvOverridesConfig(t *testing.T) {
	t.Setenv(EnvDevSecret, "from-env")
	cfg, err := ConfigFromSource([]byte("yunzhen:\n  dev_id: id-x\n  dev_secret: from-file\n"))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.DevSecret != "from-env" {
		t.Fatalf("环境变量未覆盖: %s", cfg.DevSecret)
	}
}

func TestConfigValidateMissing(t *testing.T) {
	if _, err := ConfigFromSource([]byte("yunzhen:\n  dev_id: only-id\n")); err == nil {
		t.Fatal("缺少 dev_secret 时应当报错")
	}
}
