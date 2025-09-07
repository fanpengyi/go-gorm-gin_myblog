package postfunc

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
	"myblog/main/pojo"
	"net/http"
)

// 创建文章（认证用户）
func CreatePostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.GetString("username")
		var user pojo.User
		if err := db.Where("username = ?", username).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			return
		}
		var req struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		post := pojo.Post{Title: req.Title, Content: req.Content, UserID: user.ID}
		if err := db.Create(&post).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"msg": "创建成功", "postfunc": post})
	}
}

// 获取所有文章
func ListPostsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var posts []pojo.Post
		db.Preload("User").Find(&posts)
		c.JSON(http.StatusOK, gin.H{"posts": posts})
	}
}

// 获取单个文章详情
func GetPostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var post pojo.Post
		id := c.Param("id")
		if err := db.Preload("User").First(&post, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"postfunc": post})
	}
}

// 更新文章（仅作者）
func UpdatePostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.GetString("username")
		var user pojo.User
		if err := db.Where("username = ?", username).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			return
		}
		var post pojo.Post
		if err := c.ShouldBindBodyWith(&post, binding.JSON); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.First(&post, post.ID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		if post.UserID != user.ID {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
			return
		}
		var req struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		post.Title = req.Title
		post.Content = req.Content
		db.Save(&post)
		c.JSON(http.StatusOK, gin.H{"msg": "更新成功", "postfunc": post})
	}
}

// 删除文章（仅作者）
func DeletePostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.GetString("username")
		var user pojo.User
		if err := db.Where("username = ?", username).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			return
		}
		var post pojo.Post
		if err := c.ShouldBindJSON(&post); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.First(&post, post.ID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		if post.UserID != user.ID {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
			return
		}
		db.Delete(&post)
		c.JSON(http.StatusOK, gin.H{"msg": "删除成功"})
	}
}
