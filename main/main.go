package main

import (
	"github.com/gin-gonic/gin"
	"myblog/main/commentfunc"
	"myblog/main/pojo"
	postfunc "myblog/main/postfunc"
	userfunc "myblog/main/userfunc"
	"net/http"
)

func main() {
	// 初始化数据库

	r := gin.Default()

	db := userfunc.GetDBConnection()

	pojo.Run(db)

	// 注册和登录处理函数需要传递db参数
	r.POST("/register", func(c *gin.Context) {
		userfunc.RegisterHandler(db, c)
	})

	r.POST("/login", func(c *gin.Context) {
		userfunc.LoginHandler(db, c)
	})

	/**
	  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImZweSIsImV4cCI6MTc1NzMyNDAxNX0.NOyAqc1f6DXzpr_CZH742dyg9E8o4zPYRrhuMUgmG28"


	*/
	r.GET("/profile", userfunc.AuthMiddleware, func(c *gin.Context) {
		username := c.GetString("username")
		c.JSON(http.StatusOK, gin.H{"msg": "认证成功", "username": username})
	})

	//后续进行任何操作都需要添加认证中间件

	// 文章相关接口分组
	posts := r.Group("/posts")
	posts.Use(userfunc.AuthMiddleware)

	{
		posts.GET("/getlist", postfunc.ListPostsHandler(db))  // 获取所有文章
		posts.GET("/get", postfunc.GetPostHandler(db))        // 获取单个文章详情
		posts.POST("/create", postfunc.CreatePostHandler(db)) // 创建文章
		posts.POST("/update", postfunc.UpdatePostHandler(db)) // 更新文章
		posts.POST("/delete", postfunc.DeletePostHandler(db)) // 删除文章
	}

	comments := r.Group("/comments")
	{
		comments.POST("/create", userfunc.AuthMiddleware, commentfunc.CreateCommentHandler(db)) // 创建评论
		comments.GET("/getall", commentfunc.ListCommentsByPostHandler(db))                      // 获取某文章评论列表
	}

	r.Run(":8089")

}
