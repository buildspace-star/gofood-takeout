package main

import (
	"fmt"
	"log"

	"gofood-takeout/internal/config"
	adminHandler "gofood-takeout/internal/handler/admin"
	notifyHandler "gofood-takeout/internal/handler/notify"
	userHandler "gofood-takeout/internal/handler/user"
	"gofood-takeout/internal/middleware"
	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"
	"gofood-takeout/internal/service"
	"gofood-takeout/internal/task"
	"gofood-takeout/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	_ "gofood-takeout/docs"
)

// @title           GoFood 外卖 API
// @version         1.0
// @description     GoFood 外卖系统后端接口文档
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name token

func main() {
	if err := config.Load("config.yaml"); err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := gorm.Open(mysql.Open(config.C.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     config.C.Redis.Addr(),
		Password: config.C.Redis.Password,
		DB:       config.C.Redis.DB,
	})

	empRepo := repository.NewEmployeeRepo(db)
	catRepo := repository.NewCategoryRepo(db)
	dishRepo := repository.NewDishRepo(db)
	flavorRepo := repository.NewDishFlavorRepo(db)
	setmealRepo := repository.NewSetmealRepo(db)
	setmealDishRepo := repository.NewSetmealDishRepo(db)
	orderRepo := repository.NewOrderRepo(db)
	orderDetailRepo := repository.NewOrderDetailRepo(db)
	userRepo := repository.NewUserRepo(db)
	addressRepo := repository.NewAddressBookRepo(db)
	cartRepo := repository.NewShoppingCartRepo(db)
	redisRepo := repository.NewRedisRepo(rdb)
	mailSvc := service.NewMailService()

	empSvc := service.NewEmployeeService(empRepo)
	catSvc := service.NewCategoryService(catRepo, rdb)
	dishSvc := service.NewDishService(dishRepo, flavorRepo, catRepo, rdb)
	setmealSvc := service.NewSetmealService(setmealRepo, setmealDishRepo, catRepo, rdb)
	orderSvc := service.NewOrderService(orderRepo, orderDetailRepo, cartRepo, addressRepo, userRepo)
	userSvc := service.NewUserService(userRepo, rdb, mailSvc)
	addressSvc := service.NewAddressBookService(addressRepo)
	cartSvc := service.NewShoppingCartService(cartRepo, dishRepo, setmealRepo)
	reportSvc := service.NewReportService(orderRepo, userRepo)

	empH := adminHandler.NewEmployeeHandler(empSvc)
	catH := adminHandler.NewCategoryHandler(catSvc)
	dishH := adminHandler.NewDishHandler(dishSvc)
	setmealH := adminHandler.NewSetmealHandler(setmealSvc)
	orderH := adminHandler.NewOrderHandler(orderSvc)
	reportH := adminHandler.NewReportHandler(reportSvc)
	commonH := adminHandler.NewCommonHandler()
	shopH := adminHandler.NewShopHandler(redisRepo)
	wsH := adminHandler.NewWorkSpaceHandler(db)

	userH := userHandler.NewUserHandler(userSvc)
	userAddrH := userHandler.NewAddressBookHandler(addressSvc)
	userCartH := userHandler.NewShoppingCartHandler(cartSvc)
	userOrderH := userHandler.NewOrderHandler(orderSvc)
	userCatH := userHandler.NewCategoryHandler(catSvc)
	userDishH := userHandler.NewDishHandler(dishSvc)
	userSetmealH := userHandler.NewSetmealHandler(setmealSvc)
	userShopH := userHandler.NewShopHandler(redisRepo)

	payH := notifyHandler.NewPayNotifyHandler(orderSvc)

	r := gin.New()
	r.Use(gin.Logger(), middleware.RecoveryMiddleware(), middleware.CorsMiddleware())
	r.Static("/uploads", "./uploads")
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	admin := r.Group("/admin")
	{
		admin.POST("/employee/login", empH.Login)
		admin.POST("/employee/logout", empH.Logout)

		adminUse := admin.Group("").Use(middleware.JWTAdminMiddleware())
		{
			adminUse.POST("/employee", empH.Create)
			adminUse.GET("/employee/page", empH.PageQuery)
			adminUse.GET("/employee/:id", empH.FindByID)
			adminUse.PUT("/employee", empH.Update)
			adminUse.POST("/employee/status/:status", empH.UpdateStatus)
			adminUse.PUT("/employee/editPassword", empH.UpdatePassword)

			adminUse.POST("/category", catH.Create)
			adminUse.GET("/category/page", catH.PageQuery)
			adminUse.DELETE("/category", catH.Delete)
			adminUse.PUT("/category", catH.Update)
			adminUse.POST("/category/status/:status", catH.UpdateStatus)
			adminUse.GET("/category/list", catH.List)

			adminUse.POST("/dish", dishH.Create)
			adminUse.GET("/dish/page", dishH.PageQuery)
			adminUse.DELETE("/dish", dishH.Delete)
			adminUse.GET("/dish/:id", dishH.FindByID)
			adminUse.PUT("/dish", dishH.Update)
			adminUse.POST("/dish/status/:status", dishH.UpdateStatus)
			adminUse.GET("/dish/list", dishH.List)

			adminUse.POST("/setmeal", setmealH.Create)
			adminUse.GET("/setmeal/page", setmealH.PageQuery)
			adminUse.DELETE("/setmeal", setmealH.Delete)
			adminUse.GET("/setmeal/:id", setmealH.FindByID)
			adminUse.PUT("/setmeal", setmealH.Update)
			adminUse.POST("/setmeal/status/:status", setmealH.UpdateStatus)

			adminUse.GET("/order/conditionSearch", orderH.ConditionSearch)
			adminUse.GET("/order/statistics", orderH.Statistics)
			adminUse.GET("/order/details/:id", orderH.Details)
			adminUse.PUT("/order/confirm", orderH.Confirm)
			adminUse.PUT("/order/rejection", orderH.Rejection)
			adminUse.PUT("/order/cancel", orderH.Cancel)
			adminUse.PUT("/order/delivery/:id", orderH.Delivery)
			adminUse.PUT("/order/complete/:id", orderH.Complete)

			adminUse.GET("/report/turnoverStatistics", reportH.TurnoverStatistics)
			adminUse.GET("/report/userStatistics", reportH.UserStatistics)
			adminUse.GET("/report/ordersStatistics", reportH.OrdersStatistics)
			adminUse.GET("/report/top10", reportH.Top10)
			adminUse.GET("/report/export", reportH.Export)

			adminUse.POST("/common/upload", commonH.Upload)

			adminUse.PUT("/shop/:status", shopH.UpdateStatus)
			adminUse.GET("/shop/status", shopH.GetStatus)

			adminUse.GET("/workspace/businessData", wsH.BusinessData)
			adminUse.GET("/workspace/overviewOrders", wsH.OverviewOrders)
			adminUse.GET("/workspace/overviewDishes", wsH.OverviewDishes)
			adminUse.GET("/workspace/overviewSetmeals", wsH.OverviewSetmeals)
		}
	}

	user := r.Group("/user")
	{
		user.POST("/user/sendCode", userH.SendCode)
		user.POST("/user/login", userH.Login)
		user.GET("/shop/status", userShopH.GetStatus)

		userUse := user.Group("").Use(middleware.JWTUserMiddleware())
		{
			userUse.GET("/category/list", userCatH.List)
			userUse.GET("/dish/list", userDishH.List)
			userUse.GET("/setmeal/list", userSetmealH.List)
			userUse.GET("/setmeal/dish/:id", userSetmealH.Dish)

			userUse.GET("/addressBook/list", userAddrH.List)
			userUse.POST("/addressBook", userAddrH.Create)
			userUse.GET("/addressBook/:id", userAddrH.FindByID)
			userUse.PUT("/addressBook", userAddrH.Update)
			userUse.PUT("/addressBook/default", userAddrH.SetDefault)
			userUse.DELETE("/addressBook", userAddrH.Delete)
			userUse.GET("/addressBook/default", userAddrH.Default)

			userUse.POST("/shoppingCart/add", userCartH.Add)
			userUse.GET("/shoppingCart/list", userCartH.List)
			userUse.DELETE("/shoppingCart/clean", userCartH.Clean)
			userUse.POST("/shoppingCart/sub", userCartH.Sub)

			userUse.POST("/order/submit", userOrderH.Submit)
			userUse.PUT("/order/payment", userOrderH.Payment)
			userUse.GET("/order/historyOrders", userOrderH.HistoryOrders)
			userUse.GET("/order/orderDetail/:id", userOrderH.OrderDetail)
			userUse.PUT("/order/cancel/:id", userOrderH.Cancel)
			userUse.POST("/order/repetition/:id", userOrderH.Repetition)
			userUse.GET("/order/reminder/:id", userOrderH.Reminder)
		}
	}

	if !db.Migrator().HasColumn(&model.User{}, "email") {
		if err := db.Migrator().AddColumn(&model.User{}, "Email"); err != nil {
			log.Printf("ensure user.email column: %v", err)
		}
	}
	if !db.Migrator().HasIndex(&model.User{}, "idx_user_email") {
		if err := db.Migrator().CreateIndex(&model.User{}, "Email"); err != nil {
			log.Printf("ensure user.email index: %v", err)
		}
	}

	r.POST("/notify/paySuccess", payH.PaySuccess)

	go websocket.DefaultHub.Run()
	r.GET("/ws", func(c *gin.Context) {
		websocket.HandleWebSocket(websocket.DefaultHub)(c.Writer, c.Request)
	})

	orderTask := task.NewOrderTask(orderRepo)
	c := cron.New()
	c.AddFunc("*/30 * * * *", func() {
		orderTask.CancelTimeoutOrders()
	})
	c.Start()
	defer c.Stop()

	addr := fmt.Sprintf(":%d", config.C.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
