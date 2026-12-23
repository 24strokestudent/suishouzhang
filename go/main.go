package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"suishouzhang/middleware"
	"suishouzhang/store"
	"suishouzhang/util"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type LoginRequest struct {
	Password string `json:"password"`
	Username string `json:"username"`
}

func main() {
	s := os.Getenv("DB_URL")
	if s == "" {
		s = "postgresql://root:secret@localhost:5432/suishouzhang?sslmode=disable"

	}
	err := store.InitDB(s)
	if err != nil {
		log.Fatal(err)

	}
	r := gin.Default()

	r.POST("/api/auth/register", func(c *gin.Context) {
		req := RegisterRequest{}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return

		}
		S := strings.TrimSpace(req.Username)
		P := strings.TrimSpace(req.Password)

		if utf8.RuneCountInString(S) < 3 {

			c.JSON(http.StatusBadRequest, gin.H{"error": "错误用户名太短"})
			return
		}
		if utf8.RuneCountInString(S) > 32 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "错误用户名太长"})
			return
		}

		if utf8.RuneCountInString(P) < 6 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "错误密码太短"})
			return
		}
		if len(P) > 72 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "错误密码太长"})
			return
		}
		user, errs := store.CreateUser(S, P)
		if errs != nil {
			if errors.Is(errs, store.ErrUserExists) {
				c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在"})
				return

			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"id": user.Userid, "username": user.Username})

	})
	r.POST("/api/auth/login", func(c *gin.Context) {

		req := LoginRequest{}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		S := strings.TrimSpace(req.Username)
		P := strings.TrimSpace(req.Password)
		if S == "" || P == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请填写用户名和密码"})
			return
		}

		user, errs := store.GetUserByName(S)
		if errs != nil {
			if errors.Is(errs, store.ErrUserNotFound) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
				return

			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(P)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
			return

		}
		token := util.RandomString(32)
		errs = store.SaveToken(S, token)
		if errs != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"id": user.Userid, "username": user.Username, "token": token})

	})
	auth := r.Group("/api", middleware.Auth())

	auth.GET("/auth/me", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{"id": c.GetInt64("user_id"), "username": c.GetString("username")})
	})
	auth.POST("/auth/logout", func(c *gin.Context) {

		token := c.MustGet("token").(string)
		user, errs := store.DeleteToken(token)
		if errs != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "user": user})

	})
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api") {
			c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
			return
		}
		if p == "/" {
			p = "/index.html"
		}
		p = path.Clean(p)
		if strings.Contains(p, "..") == true {
			c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
			return
		}

		p = filepath.Join("./web", p)
		c.File(p)

	})
	auth.GET("/categories", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{"items": []string{}})
	})

	r.Run()

}
