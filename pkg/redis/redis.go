package Redis

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/go-redis/redis"
)

var client redis.UniversalClient

func init() {
	redisHost := "localhost"
	if rh := os.Getenv("REDIS_HOST"); rh != "" {
		redisHost = rh
	}
	redisPort := "6379"
	if rp := os.Getenv("REDIS_PORT"); rp != "" {
		redisPort = rp
	}

	redisAddr := redisHost + ":" + redisPort

	if isClusterEnabled() {
		clusterClient := redis.NewClusterClient(&redis.ClusterOptions{
			Addrs: []string{redisAddr},
		})
		if err := clusterClient.Ping().Err(); err != nil {
			panic("Unable to connect to Redis cluster: " + err.Error())
		}
		client = clusterClient
	} else {
		singleClient := redis.NewClient(&redis.Options{
			Addr: redisAddr,
		})
		if err := singleClient.Ping().Err(); err != nil {
			panic("Unable to connect to Redis: " + err.Error())
		}
		client = singleClient
	}

	fmt.Println("")
	fmt.Println("***************** Redis client connected *****************")
	fmt.Println("")
}

func isClusterEnabled() bool {
	// Add your logic to determine if Redis cluster is enabled
	// For example, you can check an environment variable or a configuration flag
	return false
}

func SetKeyValue(key string, value interface{}, expiration time.Duration) error {
	json, err := json.Marshal(value)
	if err != nil {
		fmt.Println(err)
	}
	err = client.Set(key, json, expiration).Err()
	if err != nil {
		fmt.Println(err)
	}
	return nil
}

func GetKeyValue(key string, src interface{}) error {
	val, err := client.Get(key).Result()
	if err == redis.Nil || err != nil {
		return err
	}
	err = json.Unmarshal([]byte(val), &src)
	if err != nil {
		return err
	}
	return nil
}
