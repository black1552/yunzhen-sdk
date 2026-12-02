// 示例：接收 6.1 体质辨识回调。
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/black1552/yunzhen-sdk/physique"
	"github.com/black1552/yunzhen-sdk/yunzhen"
)

func main() {
	core, err := yunzhen.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	defer core.Close()
	svc := physique.New(core)

	http.Handle("/callback", svc.CallbackHandler(func(_ context.Context, p *physique.CallbackPayload) error {
		switch p.ReturnType {
		case physique.ReturnTypePrejudgeOK:
			log.Println("预判合格:", p.OutID)
		case physique.ReturnTypePrejudgeNG:
			log.Println("预判失败:", p.ErrorMessage())
		case physique.ReturnTypeResult:
			plan, err := p.Result.TreatPlan()
			if err != nil {
				return err
			}
			log.Printf("体质=%s 诊断=%s", p.Result.ConstitutionNames, plan.DiagnosticResults)
		case physique.ReturnTypeError:
			log.Println("检测失败:", p.ErrorMessage())
		}
		return nil
	}))

	addr := os.Getenv("YUNZHEN_LISTEN")
	if addr == "" {
		addr = ":8080"
	}
	log.Println("监听", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
