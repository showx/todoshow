package handlers

import (
	"todoshow/middleware"
	"todoshow/models"
	"todoshow/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProjectHandler struct {
	DB *gorm.DB
}

type projectReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type memberReq struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

func (h *ProjectHandler) isMember(projectID, userID uint) (*models.ProjectMember, bool) {
	var m models.ProjectMember
	err := h.DB.Where("project_id = ? AND user_id = ?", projectID, userID).First(&m).Error
	return &m, err == nil
}

func (h *ProjectHandler) requireMember(c *gin.Context, projectID uint) (*models.ProjectMember, bool) {
	uid := middleware.CurrentUserID(c)
	m, ok := h.isMember(projectID, uid)
	if !ok {
		utils.Forbidden(c, "你不是该项目成员")
		return nil, false
	}
	return m, true
}

func (h *ProjectHandler) List(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var projects []models.Project
	h.DB.Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("project_members.user_id = ?", uid).
		Preload("Owner").
		Order("projects.updated_at DESC").
		Find(&projects)
	utils.OK(c, projects)
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		utils.BadRequest(c, "项目名称不能为空")
		return
	}
	uid := middleware.CurrentUserID(c)
	p := models.Project{Name: req.Name, Description: req.Description, OwnerID: uid}
	if err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		m := models.ProjectMember{ProjectID: p.ID, UserID: uid, Role: "owner"}
		return tx.Create(&m).Error
	}); err != nil {
		utils.ServerError(c, "创建项目失败")
		return
	}
	h.DB.Preload("Owner").First(&p, p.ID)
	utils.OK(c, p)
}

func (h *ProjectHandler) Get(c *gin.Context) {
	id := parseUintParam(c, "id")
	if id == 0 {
		utils.BadRequest(c, "无效的项目 ID")
		return
	}
	if _, ok := h.requireMember(c, id); !ok {
		return
	}
	var p models.Project
	if err := h.DB.Preload("Owner").First(&p, id).Error; err != nil {
		utils.NotFound(c, "项目不存在")
		return
	}
	utils.OK(c, p)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	id := parseUintParam(c, "id")
	m, ok := h.requireMember(c, id)
	if !ok {
		return
	}
	if m.Role == "member" {
		utils.Forbidden(c, "没有权限修改项目")
		return
	}
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		utils.BadRequest(c, "项目名称不能为空")
		return
	}
	if err := h.DB.Model(&models.Project{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
	}).Error; err != nil {
		utils.ServerError(c, "更新失败")
		return
	}
	var p models.Project
	h.DB.Preload("Owner").First(&p, id)
	utils.OK(c, p)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	id := parseUintParam(c, "id")
	m, ok := h.requireMember(c, id)
	if !ok {
		return
	}
	if m.Role != "owner" {
		utils.Forbidden(c, "只有负责人可以删除项目")
		return
	}
	h.DB.Transaction(func(tx *gorm.DB) error {
		var ids []uint
		tx.Model(&models.WorkItem{}).Where("project_id = ?", id).Pluck("id", &ids)
		if len(ids) > 0 {
			tx.Where("work_item_id IN ?", ids).Delete(&models.Comment{})
		}
		tx.Where("project_id = ?", id).Delete(&models.WorkItem{})
		tx.Where("project_id = ?", id).Delete(&models.Iteration{})
		tx.Where("project_id = ?", id).Delete(&models.ProjectMember{})
		return tx.Delete(&models.Project{}, id).Error
	})
	utils.OK(c, gin.H{"ok": true})
}

func (h *ProjectHandler) Members(c *gin.Context) {
	id := parseUintParam(c, "id")
	if _, ok := h.requireMember(c, id); !ok {
		return
	}
	var members []models.ProjectMember
	h.DB.Where("project_id = ?", id).Preload("User").Order("id ASC").Find(&members)
	utils.OK(c, members)
}

func (h *ProjectHandler) AddMember(c *gin.Context) {
	id := parseUintParam(c, "id")
	m, ok := h.requireMember(c, id)
	if !ok {
		return
	}
	if m.Role == "member" {
		utils.Forbidden(c, "没有权限添加成员")
		return
	}
	var req memberReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" {
		utils.BadRequest(c, "请填写用户名")
		return
	}
	role := req.Role
	if role != "admin" && role != "member" {
		role = "member"
	}
	var user models.User
	if err := h.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}
	if _, exists := h.isMember(id, user.ID); exists {
		utils.BadRequest(c, "该用户已是项目成员")
		return
	}
	pm := models.ProjectMember{ProjectID: id, UserID: user.ID, Role: role}
	if err := h.DB.Create(&pm).Error; err != nil {
		utils.ServerError(c, "添加失败")
		return
	}
	h.DB.Preload("User").First(&pm, pm.ID)
	utils.OK(c, pm)
}

func (h *ProjectHandler) RemoveMember(c *gin.Context) {
	id := parseUintParam(c, "id")
	userID := parseUintParam(c, "userId")
	m, ok := h.requireMember(c, id)
	if !ok {
		return
	}
	if m.Role == "member" {
		utils.Forbidden(c, "没有权限移除成员")
		return
	}
	var target models.ProjectMember
	if err := h.DB.Where("project_id = ? AND user_id = ?", id, userID).First(&target).Error; err != nil {
		utils.NotFound(c, "成员不存在")
		return
	}
	if target.Role == "owner" {
		utils.BadRequest(c, "不能移除项目负责人")
		return
	}
	h.DB.Delete(&target)
	utils.OK(c, gin.H{"ok": true})
}

func (h *ProjectHandler) Dashboard(c *gin.Context) {
	id := parseUintParam(c, "id")
	if _, ok := h.requireMember(c, id); !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	stats := models.DashboardStats{ByTypeStatus: map[string]int64{}}

	countBy := func(cond string, args ...interface{}) int64 {
		var n int64
		h.DB.Model(&models.WorkItem{}).Where("project_id = ?", id).Where(cond, args...).Count(&n)
		return n
	}

	stats.StoryTotal = countBy("type = ?", models.TypeStory)
	stats.TaskTotal = countBy("type = ?", models.TypeTask)
	stats.BugTotal = countBy("type = ?", models.TypeBug)
	stats.Todo = countBy("status = ?", models.StatusTodo)
	stats.InProgress = countBy("status = ?", models.StatusInProgress)
	stats.Testing = countBy("status = ?", models.StatusTesting)
	stats.Done = countBy("status = ?", models.StatusDone)
	stats.MyAssigned = countBy("assignee_id = ?", uid)

	rows := []struct {
		Type   string
		Status string
		Cnt    int64
	}{}
	h.DB.Model(&models.WorkItem{}).
		Select("type, status, count(*) as cnt").
		Where("project_id = ?", id).
		Group("type, status").
		Scan(&rows)
	for _, r := range rows {
		stats.ByTypeStatus[r.Type+"_"+r.Status] = r.Cnt
	}

	h.DB.Where("project_id = ?", id).
		Preload("Assignee").
		Preload("Creator").
		Preload("Iteration").
		Order("updated_at DESC").
		Limit(8).
		Find(&stats.RecentWorkItems)

	utils.OK(c, stats)
}
