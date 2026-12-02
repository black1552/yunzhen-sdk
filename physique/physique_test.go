package physique

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	gaes "github.com/black1552/go-utils/crypto/aes"
	gorsa "github.com/black1552/go-utils/crypto/rsa"
	gob64 "github.com/black1552/go-utils/encoding/base64"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

func newKeys(t *testing.T) (string, string) {
	t.Helper()
	key, err := gorsa.GenerateKey(2048)
	if err != nil {
		t.Fatalf("生成密钥失败: %v", err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	pubDER, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	return gob64.Encode(der), gob64.Encode(pubDER)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func TestPrejudgeAndDetect(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(yunzhen.PathToken, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"code": 0, "msg": "成功", "data": map[string]any{
			"access_token": "mock-token", "expires_in": 100,
		}})
	})
	mux.HandleFunc(PathPrejudge, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mock-token" {
			t.Errorf("鉴权头异常: %s", r.Header.Get("Authorization"))
		}
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			t.Errorf("解析表单失败: %v", err)
		}
		if r.FormValue("outId") != "10001" {
			t.Errorf("outId 异常")
		}
		if _, _, err := r.FormFile("images"); err != nil {
			t.Errorf("缺少 images: %v", err)
		}
		writeJSON(w, map[string]any{"code": 0, "msg": "成功"})
	})
	mux.HandleFunc(PathDetect, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			t.Errorf("解析表单失败: %v", err)
		}
		if r.FormValue("encryptData") == "" {
			t.Error("encryptData 不能为空")
		}
		writeJSON(w, map[string]any{"code": 0, "msg": "成功", "data": 20})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	priv, pub := newKeys(t)
	aesKey, _ := gaes.GenerateKey(16)
	core, err := yunzhen.NewClient(yunzhen.Config{
		BaseURL: srv.URL, DevID: "dev", DevSecret: "secret",
		DevRSAPrivateKey: priv, RSAPublicKey: pub, AESKey: gob64.Encode(aesKey),
	})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	svc := New(core)

	img := yunzhen.FileFromBytes("tongue.png", []byte("fake"))
	if err := svc.Prejudge(context.Background(), PrejudgeRequest{
		OutID: "10001", Images: img, ReturnURL: "https://example.com/cb",
	}); err != nil {
		t.Fatalf("预判失败: %v", err)
	}

	sec, err := svc.Detect(context.Background(), DetectRequest{
		OutID: "10001", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1),
	})
	if err != nil {
		t.Fatalf("检测失败: %v", err)
	}
	if sec != 20 {
		t.Fatalf("预计秒数异常: %d", sec)
	}
}

func TestCallbackParseAndTreatPlan(t *testing.T) {
	priv, pub := newKeys(t)
	aesKey, _ := gaes.GenerateKey(16)
	core, _ := yunzhen.NewClient(yunzhen.Config{
		DevID: "dev", DevSecret: "secret",
		DevRSAPrivateKey: priv, RSAPublicKey: pub, AESKey: gob64.Encode(aesKey),
	})
	svc := New(core)

	outID := "42"
	plain := `{"outId":"42","returnType":1,"result":{"constitutionNames":"气虚痰湿",` +
		`"treatPlanJson":"{\"diagnostic_results\":\"气虚\"}"}}`
	cipher, err := yunzhen.AESEncrypt(plain, gob64.Encode(aesKey))
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	sig, _ := yunzhen.SignRSAMD5(outID, priv)

	payload, err := svc.ParseCallback(yunzhen.Callback{OutID: outID, Signature: sig, EncryptData: cipher})
	if err != nil {
		t.Fatalf("解析回调失败: %v", err)
	}
	if !payload.IsSuccess() {
		t.Fatal("应当为最终结果")
	}
	plan, err := payload.Result.TreatPlan()
	if err != nil || plan.DiagnosticResults != "气虚" {
		t.Fatalf("健康指导方案解析异常: %+v err=%v", plan, err)
	}
}
