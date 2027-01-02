package main

import (
	v1handler "npbtruong/lesson04/internal/v1/handler"
	v2handler "npbtruong/lesson04/internal/v2/handler"
	"npbtruong/lesson04/middleware"
	"npbtruong/lesson04/utils"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	//r.Use(middleware.BasicMiddleware()) // set middleware toàn cục

	if err := utils.RegisterValidators(); err != nil {
		panic(err)
	}

	v1 := r.Group("/api/v1")
	{
		user := v1.Group("/users")
		{
			userHandlerV1 := v1handler.NewUserHandler()
			user.GET("", userHandlerV1.GetUsersV1)
			user.GET("/:id", userHandlerV1.GetUsersByIdV1)
			user.GET("/admin/:uuid", userHandlerV1.GetUsersByUuidV1)
			user.POST("", userHandlerV1.CreateUsersV1)
			user.PUT("/:id", userHandlerV1.UpdateUsersV1)
			user.DELETE("/:id", userHandlerV1.DeleteUsersV1)
		}

		product := v1.Group("/products")
		{
			productHandlerV1 := v1handler.NewProductHandler()
			product.GET("", productHandlerV1.GetProductsV1)
			product.GET("/:slug", productHandlerV1.GetProductsBySlugV1)
			product.POST("", productHandlerV1.CreateProductsV1)
			product.PUT("/:id", productHandlerV1.UpdateProductsV1)
			product.DELETE("/:id", productHandlerV1.DeleteProductsV1)
		}

		category := v1.Group("/categories").Use(middleware.BasicMiddleware()) // set middleware group
		{
			categoryHandlerV1 := v1handler.NewCategoryHandler()
			category.GET("/:category", categoryHandlerV1.GetCategoryByCategoryV1)
			category.POST("/", categoryHandlerV1.PostCategoriesV1)
		}

		new := v1.Group("/news")
		{
			newHandlerV1 := v1handler.NewNewsHandler()
			new.GET("/", middleware.BasicMiddleware(), newHandlerV1.GetNewsV1) // set middleware cho 1 route
			new.GET("/:slug", newHandlerV1.GetNewsV1)
			new.POST("/", newHandlerV1.PostNewsV1)
			new.POST("/upload-file", newHandlerV1.PostUploadFileNewsV1)
			new.POST("/upload-multiple-file", newHandlerV1.PostUploadMultipleFileNewsV1)
		}
	}

	v2 := r.Group("/api/v2")
	{
		user := v2.Group("/users")
		{
			userHandlerV2 := v2handler.NewUserHandler()
			user.GET("", userHandlerV2.GetUsersV2)
			user.GET("/:id", userHandlerV2.GetUsersByIdV2)
			user.POST("", userHandlerV2.CreateUsersV2)
			user.PUT("/:id", userHandlerV2.UpdateUsersV2)
			user.DELETE("/:id", userHandlerV2.DeleteUsersV2)
		}
	}

	r.StaticFS("/images", gin.Dir("./uploads", false))
	r.Run(":8080")
}
