// 示例：6.1 体质辨识——预判 + 提交检测。
//
// 运行前设置环境变量：
//
//	YUNZHEN_DEV_ID / YUNZHEN_DEV_SECRET / YUNZHEN_DEV_RSA_PRIVATE_KEY
//	YUNZHEN_RSA_PUBLIC_KEY / YUNZHEN_AES_KEY / YUNZHEN_RETURN_URL / YUNZHEN_IMAGE
package main

import (
	"context"
	"log"
	"os"
	"time"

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

	imgPath := os.Getenv("YUNZHEN_IMAGE")
	if imgPath == "" {
		imgPath = "tongue.png"
	}
	img, err := yunzhen.FileFromPath(imgPath)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	outID := time.Now().Format("20060102150405")
	if err := svc.Prejudge(ctx, physique.PrejudgeRequest{
		OutID:     outID,
		Images:    img,
		ReturnURL: os.Getenv("YUNZHEN_RETURN_URL"),
	}); err != nil {
		log.Fatalf("预判失败: %v", err)
	}

	seconds, err := svc.Detect(ctx, physique.DetectRequest{
		OutID:       outID,
		Age:         yunzhen.IntPtr(30),
		Sex:         yunzhen.IntPtr(yunzhen.SexMale),
		DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
	})
	if err != nil {
		log.Fatalf("提交检测失败: %v", err)
	}
	log.Printf("检测已受理，预计 %d 秒完成", seconds)
}
