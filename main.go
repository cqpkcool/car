package main

import (
	"fmt"
	"log"
	"mbs/config"
	"mbs/internal/database"
	"mbs/internal/router"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// 初始化配置
	cfg := config.InitConfig()
	// 设置gin模式
	gin.SetMode(cfg.Server.Mode)
	// 创建gin引擎gin.SetJSONMarshal()
	r := gin.Default()
	// 初始化数据库连接
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("Error initializing database: %s", err)
	}
	defer database.Close()

	// 初始化Redis连接
	// if err := redis.InitRedis(&cfg); err != nil {
	// 	log.Fatalf("Error initializing Redis: %s", err)
	// }
	// // 确保在程序退出时关闭Redis连接
	// defer redis.Close()

	// 初始化路由
	router.InitRouter(r)

	// 添加 swagger 路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Error starting server: %s", err)
	}
}
