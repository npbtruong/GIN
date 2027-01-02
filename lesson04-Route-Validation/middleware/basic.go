package middleware

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func BasicMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		// Trước khi vào handler
		log.Println("Start Func - check from Middlerware")

		ctx.Writer.Write([]byte("Start Func - check from Middlerware"))

		ctx.Next() //vào Handler

		// Sau khi handler xử lí xong
		log.Println("End Func - check from Middlerware")

		fmt.Fprint(ctx.Writer, "End Func - check from Middlerware")

	}
}
