package handlers

import (
	"todoshow/models"
	"todoshow/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IterationHandler struct {
	DB *gorm.DB
	P  *ProjectHandler
}

type iterationReq struct {
	Name      string `json:"name"`
	Goal      string `json:"goal"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Status    string `json:"status"`
}

func (h *IterationHandler) List(c *gin.Context) {
	pid := parseUintParam(c, "id")
	if _, ok := h.P.requireMember(c, pid); !ok {
		return
	}
	var list []models.Iteration
	h.DB.Where("project_id = ?", pid).Order("id DESC").Find(&list)
	utils.OK(c, list)
}

func (h *IterationHandler) Create(c *gin.Context) {
	pid := parseUintParam(c, "id")
	m, ok := h.P.requireMember(c, pid)
	if !ok {
		return
	}
	if m.Role == "member" {
		utils.Forbidden(c, "没有权限创建迭代")
		return
	}
	var req iterationReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		utils.BadRequest(c, "迭代名称不能为空")
		return
	}
	status := req.Status
	if status == "" {
		status = "planning"
	}
	it := models.Iteration{
		ProjectID: pid,
		Name:      req.Name,
		Goal:      req.Goal,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Status:    status,
	}
	if err := h.DB.Create(&it).Error; err != nil {
		utils.ServerError(c, "创建失败")
		return
	}
	utils.OK(c, it)
}

func (h *IterationHandler) Update(c *gin.Context) {
	id := parseUintParam(c, "id")
	var it models.Iteration
	if err := h.DB.First(&it, id).Error; err != nil {
		utils.NotFound(c, "迭代不存在")
		return
	}
	m, ok := h.P.requireMember(c, it.ProjectID)
	if !ok {
		return
	}
	if m.Role == "member" {
		utils.Forbidden(c, "没有权限修改迭代")
		return
	}
	var req iterationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	updates["goal"] = req.Goal
	updates["start_date"] = req.StartDate
	updates["end_date"] = req.EndDate
	if req.Status != "" {
		updates["status"] = req.Status
	}
	h.DB.Model(&it).Updates(updates)
	h.DB.First(&it, id)
	utils.OK(c, it)
}

func (h *IterationHandler) Delete(c *gin.Context) {
	id := parseUintParam(c, "id")
	var it models.Iteration
	if err := h.DB.First(&it, id).Error; err != nil {
		utils.NotFound(c, "迭代不存在")
		return
	}
	m, ok := h.P.requireMember(c, it.ProjectID)
	if !ok {
		return
	}
	if m.Role == "member" {
		utils.Forbidden(c, "没有权限删除迭代")
		return
	}
	h.DB.Model(&models.WorkItem{}).Where("iteration_id = ?", id).Update("iteration_id", nil)
	h.DB.Delete(&it)
	utils.OK(c, gin.H{"ok": true})
}
