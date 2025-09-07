package userfunc

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"myblog/main/pojo"
	"myblog/main/utils"
	"net/http"
	"time"
)

var jwtKey = []byte("19910405fanpy")

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func GetDBConnection() *gorm.DB {
	db, err := gorm.Open(mysql.Open("root:root@tcp(127.0.0.1:3306)/gorm?charset=utf8mb4&parseTime=True&loc=Local"))
	if err != nil {
		panic("数据库连接失败")
	}
	return db
}

func RegisterHandler(db *gorm.DB, c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	hashedPwd, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	//这里限制了用户名和邮箱唯一
	user := pojo.User{Username: req.Username, Password: string(hashedPwd), Email: req.Email}
	if err := db.Create(&user).Error; err != nil {
		utils.RespondWithError(db, c, http.StatusBadRequest, "用户名或邮箱已存在", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "注册成功"})
}

func LoginHandler(db *gorm.DB, c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	var user pojo.User
	if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		utils.RespondWithError(db, c, http.StatusUnauthorized, "用户不存在", err)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		utils.RespondWithError(db, c, http.StatusUnauthorized, "密码错误", err)
		return
	}
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(jwtKey)
	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

func AuthMiddleware(c *gin.Context) {
	tokenString := c.GetHeader("Authorization")
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "缺少token"})
		c.Abort()
		return
	}
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token无效"})
		c.Abort()
		return
	}
	c.Set("username", claims.Username)
	c.Next()
}
