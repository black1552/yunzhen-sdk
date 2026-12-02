// 示例：从项目主配置读取 yunzhen 段初始化 SDK。
package main

import (
	"log"
	"os"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

func main() {
	path := "examples/config/main.yaml"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	// 方式一：直接读项目主配置文件
	client, err := yunzhen.NewClientFromConfigFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	log.Println("初始化成功:", client.BaseURL())
}
