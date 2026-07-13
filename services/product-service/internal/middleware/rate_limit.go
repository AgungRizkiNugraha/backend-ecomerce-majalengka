package middleware

import (
	"net/http"
	"strconv"
	"time"

	"product-service/pkg/database"

	"github.com/gin-gonic/gin"
)

func LoginRateLimit(maxRequest int, window time.Duration) gin.HandlerFunc {

	return func(c *gin.Context) {

		ip := c.ClientIP()

		key := "login_rate:" + ip

		count, err := database.RDB.Incr(database.Ctx, key).Result()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{

				"error": "redis error",
			})

			c.Abort()
			return

		}

		if count == 1 {

			database.RDB.Expire(
				database.Ctx,
				key,
				window,
			)

		}

		if count > int64(maxRequest) {

			ttl, _ := database.RDB.TTL(
				database.Ctx,
				key,
			).Result()

			c.Header(
				"Retry-After",
				strconv.Itoa(int(ttl.Seconds())),
			)

			c.JSON(http.StatusTooManyRequests, gin.H{

				"error": "too many login attempts",

				"retry_after": int(ttl.Seconds()),
			})

			c.Abort()
			return

		}

		c.Next()

	}

}
