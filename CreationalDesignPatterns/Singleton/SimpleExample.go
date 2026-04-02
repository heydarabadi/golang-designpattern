package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-redis/redis/v8" // Use v8 or v9 depending on your preference
)

// --- Singleton Struct ---
type RedisClient struct {
	Client *redis.Client
}

var (
	redisInstance *RedisClient
	redisOnce     sync.Once
	redisErr      error
)

// --- Singleton Getter Function ---
func GetRedisClient(ctx context.Context) (*RedisClient, error) {
	redisOnce.Do(func() {
		// Redis connection options
		// IMPORTANT: Replace with your actual Redis server details
		redisInstance = &RedisClient{
			Client: redis.NewClient(&redis.Options{
				Addr:         "localhost:6379", // Redis server address
				Password:     "",               // No password by default
				DB:           0,                // Default DB
				PoolSize:     10,               // Default PoolSize is 10
				MinIdleConns: 2,                // Minimum idle connections
				DialTimeout:  5 * time.Second,  // Timeout for dialing
				ReadTimeout:  3 * time.Second,  // Timeout for reading
				WriteTimeout: 3 * time.Second,  // Timeout for writing
			}),
		}

		// Test the connection
		pong, err := redisInstance.Client.Ping(ctx).Result()
		if err != nil {
			redisErr = fmt.Errorf("unable to connect to Redis: %w", err)
			redisInstance.Client.Close() // Close client if ping fails
			redisInstance = nil          // Ensure instance is nil on error
			return
		}
		if pong != "PONG" {
			redisErr = fmt.Errorf("unexpected Redis response to PING: %s", pong)
			redisInstance.Client.Close()
			redisInstance = nil
			return
		}
		fmt.Println("✅ Redis client initialized successfully.")
	})

	if redisErr != nil {
		return nil, redisErr
	}
	return redisInstance, nil
}

// --- Optional: Close the Redis client ---
func CloseRedisClient() {
	if redisInstance != nil && redisInstance.Client != nil {
		err := redisInstance.Client.Close()
		if err != nil {
			fmt.Println("❌ Redis Have A Error on closing Redis Client.")
			return
		}
		fmt.Println("❌ Redis client closed.")
	}
}

// --- Example Usage ---
func main() {
	ctx := context.Background()

	// Get the singleton instance
	redisCli, err := GetRedisClient(ctx)
	if err != nil {
		fmt.Printf("Error getting Redis client: %v\n", err)
		return
	}

	// Use the Redis client
	err = redisCli.Client.Set(ctx, "mykey", "myvalue", 10*time.Minute).Err()
	if err != nil {
		fmt.Printf("Error setting key: %v\n", err)
		return
	}

	val, err := redisCli.Client.Get(ctx, "mykey").Result()
	if err == redis.Nil {
		fmt.Println("key does not exist")
	} else if err != nil {
		fmt.Printf("Error getting key: %v\n", err)
		return
	} else {
		fmt.Println("mykey:", val) // Should print "myvalue"
	}

	// Get the instance again - it should be the same
	redisCli2, err := GetRedisClient(ctx)
	if err != nil {
		fmt.Printf("Error getting Redis client again: %v\n", err)
		return
	}
	fmt.Println("redisCli == redisCli2:", redisCli == redisCli2) // Should print true

	// Close the client when your application shuts down
	// defer CloseRedisClient() // Usually called in main or shutdown handlers
}
