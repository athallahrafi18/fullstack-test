package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Order struct {
	ID         string    `gorm:"primaryKey" json:"id"`
	ProductID  string    `json:"productId"`
	Qty        int       `json:"qty"`
	UnitPrice  int       `json:"unitPrice"`
	TotalPrice int       `json:"totalPrice"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

type ProductDTO struct {
	ID    string `json:"id"`
	Price int    `json:"price"`
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	// --- DB ---
	dsn := env("DATABASE_URL", "postgresql://postgres:012004@postgres:5432/appdb")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	must(err)
	must(db.AutoMigrate(&Order{}))

	// --- Redis ---
	redisURL := env("REDIS_URL", "redis://redis:6379")
	opt, err := redis.ParseURL(redisURL)
	must(err)
	rc := redis.NewClient(opt)
	ctx := context.Background()

	// --- RabbitMQ ---
	amqpURL := env("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/")
	conn, err := amqp.Dial(amqpURL)
	must(err)
	defer conn.Close()
	ch, err := conn.Channel()
	must(err)
	defer ch.Close()
	_, err = ch.QueueDeclare("order.created", true, false, false, false, nil)
	must(err)

	// --- HTTP ---
	r := gin.Default()
	productBase := env("PRODUCT_SERVICE_URL", "http://product-service:3000")

	// POST /orders
	r.POST("/orders", func(c *gin.Context) {
		var body struct {
			ProductID string `json:"productId"`
			Qty       int    `json:"qty"`
		}
		if err := c.BindJSON(&body); err != nil || body.ProductID == "" || body.Qty <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid body"})
			return
		}

		// 1) validasi produk + ambil price
		httpClient := http.Client{Timeout: 3 * time.Second}
		resp, err := httpClient.Get(productBase + "/products/" + body.ProductID)
		if err != nil || resp.StatusCode != 200 {
			c.JSON(http.StatusNotFound, gin.H{"message": "product not found"})
			return
		}
		defer resp.Body.Close()
		var prd ProductDTO
		if err := json.NewDecoder(resp.Body).Decode(&prd); err != nil || prd.Price <= 0 {
			c.JSON(http.StatusBadGateway, gin.H{"message": "invalid product response"})
			return
		}

		// 2) simpan order
		now := time.Now().UTC()
		oid := "ord_" + now.Format("20060102T150405.000")
		order := Order{
			ID:         oid,
			ProductID:  body.ProductID,
			Qty:        body.Qty,
			UnitPrice:  prd.Price,
			TotalPrice: prd.Price * body.Qty,
			Status:     "PENDING",
			CreatedAt:  now,
		}
		if err := db.Create(&order).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "db error"})
			return
		}

		// 3) publish event order.created
		ev := map[string]any{"productId": order.ProductID, "qty": order.Qty}
		payload, _ := json.Marshal(ev)
		ctxPub, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := ch.PublishWithContext(ctxPub, "", "order.created", false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        payload,
		}); err != nil {
			log.Println("warn: publish failed:", err)
		}

		// 4) invalidasi cache list orders
		_ = rc.Del(ctx, "orders:product:"+order.ProductID).Err()

		c.JSON(http.StatusCreated, order)
	})

	// GET /orders/product/:productId (with Redis cache)
	r.GET("/orders/product/:id", func(c *gin.Context) {
		pid := c.Param("id")
		if pid == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "productId required"})
			return
		}
		cacheKey := "orders:product:" + pid

		// coba cache
		if raw, err := rc.Get(ctx, cacheKey).Result(); err == nil {
			c.Data(200, "application/json", []byte(raw))
			return
		}

		// query DB
		var list []Order
		if err := db.
			Where("product_id = ?", pid).
			Order("created_at desc").
			Limit(200).
			Find(&list).Error; err != nil {
			c.JSON(500, gin.H{"message": "db error"})
			return
		}

		resp := gin.H{"productId": pid, "orders": list, "cache": false}
		b, _ := json.Marshal(resp)
		_ = rc.Set(ctx, cacheKey, b, 5*time.Minute).Err()

		c.Data(200, "application/json", b)
	})

	port := env("PORT", "3001")
	if err := r.Run(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}