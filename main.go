package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/sashabaranov/go-openai"
	"github.com/segmentio/kafka-go"

	"enterprise-kb-agent/agent"
	"enterprise-kb-agent/api/handler"
	"enterprise-kb-agent/config"
	"enterprise-kb-agent/mcp/tools"
	"enterprise-kb-agent/pkg/vectorstore"
	"enterprise-kb-agent/rag/retriever"
	"enterprise-kb-agent/worker"
)

func main() {
	// 优先加载 .env 文件，方便本地开发
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，将使用默认环境变量")
	}

	// 初始化配置
	cfg := config.LoadConfig()

	// 初始化OpenAI客户端
	openaiConfig := openai.DefaultConfig(cfg.OpenAI.APIKey)
	openaiConfig.BaseURL = cfg.OpenAI.BaseURL
	openaiClient := openai.NewClientWithConfig(openaiConfig)

	// 初始化PostgreSQL连接池
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer pool.Close()

	// 初始化Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	// 测试Redis连接
	if _, err := redisClient.Ping(context.Background()).Result(); err != nil {
		log.Fatalf("连接Redis失败: %v", err)
	}

	// 初始化向量存储
	store := vectorstore.NewStore(pool, redisClient, openaiClient, cfg.OpenAI.EmbeddingModel)

	// 初始化RAG检索器
	retriever := retriever.NewKnowledgeRetriever(store, cfg.RAG.CacheTTL, cfg.RAG.Workers, cfg.RAG.TopK)

	// 初始化工具注册表
	registry := tools.NewRegistry()
	registry.Register(tools.NewSearchTool(retriever))
	registry.Register(tools.NewHistoryTool(store))

	// 初始化Agent
	agentInstance := agent.NewAgent(openaiClient, registry, store, cfg.OpenAI.Model)

	// 初始化Kafka生产者
	kafkaProducer := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Kafka.Brokers...),
		Topic:    cfg.Kafka.Topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer kafkaProducer.Close()

	// 初始化HTTP处理器
	chatHandler := handler.NewChatHandler(agentInstance)
	uploadHandler := handler.NewUploadHandler(kafkaProducer)

	// 初始化Gin路由
	gin.SetMode(gin.DebugMode) // 本地开发使用 DebugMode
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())

	// 配置CORS中间件
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // 允许前端来源
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API路由
	api := router.Group("/api/v1")
	{
		// 对话接口 (SSE)
		api.POST("/chat", chatHandler.Chat)

		// 文件上传
		api.POST("/upload", uploadHandler.Upload)
		api.GET("/task/:task_id", uploadHandler.GetTaskStatus)
	}

	// 启动 Kafka 消费者
	consumer := worker.NewConsumer(cfg, store)
	consumerCtx, consumerCancel := context.WithCancel(context.Background())
	go consumer.Start(consumerCtx)

	// 启动HTTP服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("服务启动于 %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务启动失败: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("关闭服务...")

	// 关闭 Kafka 消费者
	consumerCancel()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("服务关闭失败: %v", err)
	}
	log.Println("服务已关闭")
}
