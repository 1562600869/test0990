package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	port := flag.Int("port", 4392, "服务端口")
	flag.Parse()

	if err := InitDB("ceramic.db"); err != nil {
		fmt.Fprintf(os.Stderr, "数据库初始化失败: %v\n", err)
		os.Exit(1)
	}

	if err := StartServer(*port); err != nil {
		fmt.Fprintf(os.Stderr, "服务器启动失败: %v\n", err)
		os.Exit(1)
	}
}
