package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
)

func CORS() cors.Config {

	return cors.Config{

		AllowOrigins: []string{

			"http://localhost:3000",

			"http://localhost:5173",
			

		},

		AllowMethods: []string{

			"GET",
			"POST",
			"PUT",
			"DELETE",
			"PATCH",
			"OPTIONS",
		},

		AllowHeaders: []string{
			"Origin",
			"Authorization",
			"Content-Type",

		},

		ExposeHeaders: []string{

			"X-Request-ID",
		},

		AllowCredentials: true,

		MaxAge: 12 * time.Hour,
	}

}