package dao

import (
	"context"
	"fmt"
	"log"
	"os"
	"qqbot/internal/model"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDBContext(config *model.Config) (*DBContext, error) {
	redis, err := initRedis(config)
	if err != nil {
		return nil, err
	}
	pgvector, err := initPgVector(config)
	if err != nil {
		return nil, err
	}
	dbContext := &DBContext{
		PgVector: pgvector,
		Redis:    redis,
	}
	err = AutoMigrate(dbContext)
	if err != nil {
		return nil, err
	}
	return dbContext, nil
}
func AutoMigrate(dbContext *DBContext) error {
	err := dbContext.PgVector.Client.AutoMigrate(&model.MemoryModel{}, &model.MessageData{}, &model.ChatCacheModel{})
	if err != nil {
		return err
	}
	return nil
}

func initPgVector(config *model.Config) (*PgVectorContext, error) {
	pgConfig := config.Dao.PgConfig
	newContext := &PgVectorContext{
		CreateInBatchesLimit: pgConfig.MessageCreateList,
		VectorSimilarLimit:   config.Service.DBChoseVectorSimilar,
		MemoryLimit:          config.Dao.PgConfig.MemoryLimit,
	}
	url := "postgres://" + pgConfig.Username + ":" + pgConfig.Password + "@" + pgConfig.Host + ":" + pgConfig.Port + "/" + "vec_db?sslmode=disable"
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		Logger: logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		}),
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {
		return nil, fmt.Errorf("postgreSql connect error: %w", err)
	}
	if err = db.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		return nil, fmt.Errorf("postgreSQL can not support vector: %w", err)
	}
	newContext.Client = db
	return newContext, nil
}
func initRedis(config *model.Config) (*RedisContext, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	redisConfig := config.Dao.RedisConfig
	newContext := &RedisContext{
		CacheTime: redisConfig.CacheTime,
	}
	//url := "redis://" + redisConfig.Host + ":" + redisConfig.Port
	url := redisConfig.Host + ":" + redisConfig.Port
	client := redis.NewClient(&redis.Options{
		Addr:     url,
		Password: redisConfig.Password,
		DB:       0,
	})
	err := client.Ping(ctx).Err()
	if err != nil {
		return nil, fmt.Errorf("Redis Connect Error: %w", err)
	}
	newContext.Client = client
	newContext.Script = InitRedisScript()
	return newContext, nil
}
