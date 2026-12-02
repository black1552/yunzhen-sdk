package yunzhen

import (
	"net/http"
	"testing"
)

func TestClientClose(t *testing.T) {
	c, err := NewClient(Config{DevID: "d", DevSecret: "s"})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	if !c.ownsHTTP {
		t.Fatal("默认应使用 SDK 独立连接池")
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close 失败: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close 应可重复调用: %v", err)
	}
}

func TestClientInjectedHTTPClient(t *testing.T) {
	custom := &http.Client{}
	c, err := NewClient(Config{DevID: "d", DevSecret: "s", HTTPClient: custom})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	if c.ownsHTTP {
		t.Fatal("注入的 HTTPClient 不应被标记为 SDK 所有")
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close 失败: %v", err)
	}
}
