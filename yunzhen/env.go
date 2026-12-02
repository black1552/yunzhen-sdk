package yunzhen

import (
	yenv "github.com/black1552/go-utils/os/env"
)

// NewClientFromEnv 仅从进程环境变量构造客户端。
//
// 相比主配置文件方式，本函数适合容器/K8s Secret 注入场景；
// 两者都使用同一组 YUNZHEN_* 环境变量。
//
// 示例：
//
//	// export YUNZHEN_DEV_ID=xxx YUNZHEN_DEV_SECRET=yyy
//	c, err := yunzhen.NewClientFromEnv()
//	if err != nil {
//	    log.Fatal(err)
//	}
func NewClientFromEnv() (*Client, error) {
	cfg := Config{
		BaseURL:          yenv.Get(EnvBaseURL, DefaultBaseURL),
		DevID:            yenv.Get(EnvDevID),
		DevSecret:        yenv.Get(EnvDevSecret),
		DevRSAPrivateKey: yenv.Get(EnvDevRSAPrivateKey),
		RSAPublicKey:     yenv.Get(EnvRSAPublicKey),
		AESKey:           yenv.Get(EnvAESKey),
		UserAgent:        yenv.Get(EnvUserAgent),
	}
	if t := yenv.Get(EnvTimeout); t != "" {
		if d, err := parseTimeout(t); err == nil {
			cfg.Timeout = d
		}
	}
	return NewClient(cfg)
}
