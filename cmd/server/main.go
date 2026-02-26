package main

import (
	"aip-tools/internal/handlers"
	"aip-tools/internal/models"
	"embed"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
	"log"
	"os"
	"path/filepath"
	"strings"
)

//go:embed web_dist
var staticFiles embed.FS

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("未找到.env文件，使用默认配置")
	}

	// 初始化数据库
	db, err := initDB()
	if err != nil {
		log.Fatal("数据库初始化失败:", err)
	}

	// 初始化路由
	router := initRouter(db)

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8087"
	}

	log.Printf("服务器启动在端口 %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}

// initDB 初始化数据库
func initDB() (*gorm.DB, error) {
	// 使用当前工作目录
	cwd, err := os.Getwd()
	var dbPath string
	if err != nil {
		dbPath = "fund_backtest.db"
	} else {
		dbPath = filepath.Join(cwd, "fund_backtest.db")
	}

	log.Printf("数据库路径: %s", dbPath)

	// 使用SQLite数据库（纯Go实现）
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移数据库表
	if err := models.Migrate(db); err != nil {
		return nil, err
	}

	return db, nil
}

// initRouter 初始化路由
func initRouter(db *gorm.DB) *gin.Engine {
	// 设置为发布模式
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// 设置CORS中间件
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 创建API处理器
	apiHandler := handlers.NewAPIHandler(db)

	// API路由组
	api := router.Group("/api/v1")
	{
		// 投资组合相关接口
		portfolio := api.Group("/portfolios")
		{
			portfolio.POST("", apiHandler.CreatePortfolio)
			portfolio.GET("", apiHandler.ListPortfolios)
			portfolio.POST("/:id/copy", apiHandler.CopyPortfolio)
			portfolio.GET("/:id", apiHandler.GetPortfolio)
			portfolio.PUT("/:id", apiHandler.UpdatePortfolio)
			portfolio.DELETE("/:id", apiHandler.DeletePortfolio)

			// 持仓相关接口（自由组合）
			portfolio.POST("/:id/positions", apiHandler.AddPosition)
			portfolio.PUT("/positions/:position_id", apiHandler.UpdatePosition)
			portfolio.DELETE("/positions/:position_id", apiHandler.RemovePosition)

			// 资产配置相关接口（资产配置组合）
			portfolio.POST("/:id/assets", apiHandler.CreateAssetAllocation)
			portfolio.PUT("/assets/:asset_id", apiHandler.UpdateAssetAllocation)
			portfolio.DELETE("/assets/:asset_id", apiHandler.DeleteAssetAllocation)
			portfolio.POST("/assets/:asset_id/funds", apiHandler.AddFundToAsset)
			portfolio.PUT("/asset-funds/:fund_id", apiHandler.UpdateAssetFund)
			portfolio.DELETE("/asset-funds/:fund_id", apiHandler.DeleteAssetFund)
		}

		// 回测相关接口
		backtest := api.Group("/backtest")
		{
			backtest.POST("/run", apiHandler.RunBacktest)
			backtest.GET("/history/:id", apiHandler.GetBacktestHistory)
		}

		// 基金数据接口
		fund := api.Group("/funds")
		{
			fund.GET("/search", apiHandler.SearchFunds)
			fund.GET("/popular", apiHandler.GetPopularFunds)
			fund.GET("/:code", apiHandler.GetFundInfo)
			fund.GET("/:code/nav", apiHandler.GetFundNavHistory)
			fund.POST("/sync", apiHandler.SyncAllFunds) // 同步所有基金数据
		}

		// 指数数据接口
		index := api.Group("/indexes")
		{
			index.GET("/:code/nav", apiHandler.GetIndexHistory)
		}
	}

	// 静态文件服务（前端）- 使用嵌入的文件系统
	router.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.Next()
			return
		}

		// 尝试从嵌入文件服务
		path := c.Request.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		staticPath := "web_dist" + path
		content, err := staticFiles.ReadFile(staticPath)
		if err == nil {
			if strings.HasSuffix(path, ".html") {
				c.Header("Content-Type", "text/html; charset=utf-8")
			} else if strings.HasSuffix(path, ".js") {
				c.Header("Content-Type", "application/javascript; charset=utf-8")
			} else if strings.HasSuffix(path, ".css") {
				c.Header("Content-Type", "text/css; charset=utf-8")
			}
			c.Data(200, "", content)
			c.Abort()
			return
		}

		// 回退到 index.html (SPA)
		indexContent, err := staticFiles.ReadFile("web_dist/index.html")
		if err == nil {
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.Data(200, "", indexContent)
			c.Abort()
			return
		}

		c.Next()
	})

	return router
}
