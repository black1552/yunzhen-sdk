package yunzhen

import (
	"time"

	yenv "github.com/black1552/go-utils/os/env"
)

// 环境变量名。
const (
	EnvBaseURL          = "YUNZHEN_BASE_URL"
	EnvDevID            = "YUNZHEN_DEV_ID"
	EnvDevSecret        = "YUNZHEN_DEV_SECRET"
	EnvDevRSAPrivateKey = "YUNZHEN_DEV_RSA_PRIVATE_KEY"
	EnvRSAPublicKey     = "YUNZHEN_RSA_PUBLIC_KEY"
	EnvAESKey           = "YUNZHEN_AES_KEY"
	EnvTimeout          = "YUNZHEN_TIMEOUT"
)

// NewClientFromEnv 从环境变量构造客户端。
//
// 示例：
//
//	// export YUNZHEN_DEV_ID=xxx YUNZHEN_DEV_SECRET=yyy
//	c, err := yunzhen.NewClientFromEnv()
func NewClientFromEnv() (*Client, error) {
	cfg := Config{
		BaseURL:          yenv.Get(EnvBaseURL, DefaultBaseURL),
		DevID:            yenv.Get(EnvDevID),
		DevSecret:        yenv.Get(EnvDevSecret),
		DevRSAPrivateKey: yenv.Get(EnvDevRSAPrivateKey),
		RSAPublicKey:     yenv.Get(EnvRSAPublicKey),
		AESKey:           yenv.Get(EnvAESKey),
	}
	if t := yenv.Get(EnvTimeout); t != "" {
		if d, err := time.ParseDuration(t); err == nil {
			cfg.Timeout = d
		}
	}
	return NewClient(cfg)
}
