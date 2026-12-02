package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/huiweihuang/go-scaffold-hw/runtime"
	"github.com/gin-gonic/gin"
	"github.com/huiweihuang/ai_demo/config"
	"github.com/huiweihuang/ai_demo/internal/guard"
)

var limiterBuckets sync.Map

func Limiter(path string, qps float64, burst int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := ClientKey(c) + ":" + path
		if config.Conf.Redis.Enabled() && allowRedis(c, key, qps, burst) {
			c.Next()
			return
		}
		value, _ := limiterBuckets.LoadOrStore(key, guard.NewTokenBucket(qps, burst, time.Now()))
		if !value.(*guard.TokenBucket).Allow(time.Now()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": http.StatusTooManyRequests, "msg": "too many requests", "data": nil})
			return
		}
		c.Next()
	}
}

func ClientKey(c *gin.Context) string {
	value := strings.TrimSpace(c.GetHeader("Authorization"))
	if value == "" {
		value = strings.TrimSpace(c.GetHeader("X-Forwarded-For"))
	}
	if value == "" {
		value = c.ClientIP()
	}
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

const redisTokenBucketScript = `
local now = tonumber(ARGV[1])
local rate = tonumber(ARGV[2])
local burst = tonumber(ARGV[3])
local data = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(data[1]) or burst
local ts = tonumber(data[2]) or now
tokens = math.min(burst, tokens + math.max(0, now - ts) * rate / 1000)
if tokens < 1 then
  redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
  redis.call('PEXPIRE', KEYS[1], math.ceil(burst / rate * 2000))
  return 0
end
tokens = tokens - 1
redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
redis.call('PEXPIRE', KEYS[1], math.ceil(burst / rate * 2000))
return 1
`

func allowRedis(c *gin.Context, key string, qps float64, burst int) bool {
	if qps <= 0 {
		qps = 1
	}
	if burst < 1 {
		burst = 1
	}
	allowed, err := runtime.GetRedis(c.Request.Context(), "redis").Eval(
		c.Request.Context(), redisTokenBucketScript, []string{"ai_demo:limiter:" + key},
		time.Now().UnixMilli(), qps, burst,
	).Int()
	return err == nil && allowed == 1
}
