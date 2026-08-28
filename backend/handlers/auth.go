package handlers

import (
	"todoshow/config"
	"todoshow/middleware"
	"todoshow/models"
	"todoshow/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

type registerReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	if len(req.Username) < 3 || len(req.Password) < 6 {
		utils.BadRequest(c, "用户名至少 3 位，密码至少 6 位")
		return
	}
	if req.Nickname == "" {
		req.Nickname = req.Username
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.ServerError(c, "创建用户失败")
		return
	}
	user := models.User{
		Username: req.Username,
		Password: string(hash),
		Nickname: req.Nickname,
		Email:    req.Email,
	}
	if err := h.DB.Create(&user).Error; err != nil {
		utils.BadRequest(c, "用户名已存在")
		return
	}
	token, err := utils.SignToken(h.Cfg.JWTSecret, user.ID, user.Username, h.Cfg.JWTExpire)
	if err != nil {
		utils.ServerError(c, "签发令牌失败")
		return
	}
	utils.OK(c, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	var user models.User
	if err := h.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		utils.Unauthorized(c, "用户名或密码错误")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		utils.Unauthorized(c, "用户名或密码错误")
		return
	}
	token, err := utils.SignToken(h.Cfg.JWTSecret, user.ID, user.Username, h.Cfg.JWTExpire)
	if err != nil {
		utils.ServerError(c, "签发令牌失败")
		return
	}
	utils.OK(c, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Me(c *gin.Context) {
	id := middleware.CurrentUserID(c)
	var user models.User
	if err := h.DB.First(&user, id).Error; err != nil {
		utils.Unauthorized(c, "用户不存在")
		return
	}
	utils.OK(c, user)
}

func (h *AuthHandler) ListUsers(c *gin.Context) {
	q := c.Query("q")
	var users []models.User
	tx := h.DB.Model(&models.User{}).Limit(20)
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("username LIKE ? OR nickname LIKE ?", like, like)
	}
	tx.Find(&users)
	utils.OK(c, users)
}
