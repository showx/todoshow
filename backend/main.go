package main

import (
	"log"
	"os"

	"todoshow/config"
	"todoshow/database"
	"todoshow/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	db, err := database.Init(cfg.DBPath)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.SetTrustedProxies(nil)
	routes.Setup(r, db, cfg)

	addr := ":" + cfg.Port
	log.Printf("TodoShow API 已启动 http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
