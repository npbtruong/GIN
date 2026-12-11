package main

import "github.com/gin-gonic/gin"

func main() {

	r := gin.Default()
	r.GET("/demo", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "Hello, BAO",
			"info":    "DEV BAO",
		})
	})

	r.GET("/users/:user_id", func(ctx *gin.Context) {
		user_id := ctx.Param("user_id") //luôn là string nếu số thì nhớ đổi
		ctx.JSON(200, gin.H{
			"data":    "thông tin user:" + user_id,
			"user_id": user_id,
		})
	})

	r.GET("/products", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"data": "Danh sách sản phẩm",
		})
	})

	r.GET("/products/car/:product_id", func(ctx *gin.Context) {
		product_id := ctx.Param("product_id")

		color := ctx.Query("color")

		price := ctx.Query("price")

		ctx.JSON(200, gin.H{
			"data":  "Danh sách sản phẩm:" + product_id,
			"color": color,
			"price": price,
		})
	})
	r.Run(":8080")
}
