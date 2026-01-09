package main

import (
	"fmt"
	"wedo/internal/billing"
	"wedo/internal/config"
	"wedo/internal/controller"
	"wedo/internal/modbus"
	"wedo/internal/notification"
	"wedo/internal/repository"
	"wedo/internal/scheduler"
	"wedo/internal/service"
	"wedo/internal/websocket"
	"wedo/pkg/database"
	"wedo/pkg/redis"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化日志
	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// 连接数据库
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}
	redisClient := redis.NewRedisClient(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)

	// 初始化各个服务
	modbusClient := modbus.NewModbusClient(cfg.Modbus.Address)
	billingService := billing.NewBillingService(db)
	notificationService := notification.NewNotificationService(redisClient)
	deviceController := controller.NewDeviceController(modbusClient)
	billingController := controller.NewBillingController(billingService)
	notificationController := controller.NewNotificationController(notificationService)

	// 依赖注入设置
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userController := controller.NewUserController(userService)

	// 设置路由
	router := gin.Default()

	userController.RegisterRoutes(router)
	deviceController.RegisterRoutes(router)
	billingController.RegisterRoutes(router)
	notificationController.RegisterRoutes(router)

	// 启动WebSocket服务
	wsHub := websocket.NewHub()
	go wsHub.Run()

	// 启动定时任务
	scheduler := scheduler.NewScheduler()
	scheduler.Start()

	// 启动服务器
	logrus.Infof("Server starting on port %d", cfg.Server.Port)
	if err := router.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		logrus.Fatalf("Failed to start server: %v", err)
	}
}
