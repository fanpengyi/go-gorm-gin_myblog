package commentfunc

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"myblog/main/pojo"
	"myblog/main/utils"
	"net/http"
)

// 创建评论（认证用户）
func CreateCommentHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.GetString("username")
		var user pojo.User
		if err := db.Where("username = ?", username).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			return
		}
		var req struct {
			PostID  uint   `json:"post_id"`
			Content string `json:"content"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		var post pojo.Post
		if err := db.First(&post, req.PostID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		comment := pojo.Comment{
			Content: req.Content,
			UserID:  user.ID,
			PostID:  req.PostID,
		}
		if err := db.Create(&comment).Error; err != nil {
			utils.RespondWithError(db, c, http.StatusInternalServerError, "创建评论失败", err)
			return
		}
		var createdComment pojo.Comment
		db.Preload("User").Preload("Post").First(&createdComment, comment.ID)
		c.JSON(http.StatusOK, gin.H{"msg": "评论成功", "comment": createdComment})
	}
}

// 获取某篇文章的所有评论列表
func ListCommentsByPostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		//c.Param("post_id") 一般是uri传参
		//postID := c.Param("post_id")
		postID := c.Query("post_id")
		var post pojo.Post
		if err := db.First(&post, postID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		var comments []pojo.Comment
		db.Preload("User").Where("post_id = ?", postID).Order("created_at DESC").Find(&comments)
		c.JSON(http.StatusOK, gin.H{"comments": comments, "total": len(comments)})
	}
}
