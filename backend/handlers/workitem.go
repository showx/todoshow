package handlers

import (
	"todoshow/middleware"
	"todoshow/models"
	"todoshow/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WorkItemHandler struct {
	DB *gorm.DB
	P  *ProjectHandler
}

type workItemReq struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	AssigneeID  *uint  `json:"assigneeId"`
	IterationID *uint  `json:"iterationId"`
	ParentID    *uint  `json:"parentId"`
}

func nextNumber(db *gorm.DB, projectID uint) int {
	var max int
	db.Model(&models.WorkItem{}).Where("project_id = ?", projectID).Select("COALESCE(MAX(number), 0)").Scan(&max)
	return max + 1
}

func validType(t string) bool {
	return t == models.TypeStory || t == models.TypeTask || t == models.TypeBug
}

func validStatus(s string) bool {
	return s == models.StatusTodo || s == models.StatusInProgress || s == models.StatusTesting || s == models.StatusDone
}

func (h *WorkItemHandler) load(id uint) (models.WorkItem, error) {
	var item models.WorkItem
	tx := h.DB.Preload("Assignee").Preload("Creator").Preload("Iteration")
	err := tx.First(&item, id).Error
	return item, err
}

func (h *WorkItemHandler) List(c *gin.Context) {
	pid := parseUintParam(c, "id")
	if _, ok := h.P.requireMember(c, pid); !ok {
		return
	}
	tx := h.DB.Model(&models.WorkItem{}).Where("project_id = ?", pid)
	if t := c.Query("type"); t != "" {
		tx = tx.Where("type = ?", t)
	}
	if s := c.Query("status"); s != "" {
		tx = tx.Where("status = ?", s)
	}
	if p := c.Query("priority"); p != "" {
		tx = tx.Where("priority = ?", p)
	}
	if a := c.Query("assigneeId"); a != "" {
		if a == "0" {
			tx = tx.Where("assignee_id IS NULL")
		} else {
			tx = tx.Where("assignee_id = ?", a)
		}
	}
	if it := c.Query("iterationId"); it != "" {
		if it == "0" {
			tx = tx.Where("iteration_id IS NULL")
		} else {
			tx = tx.Where("iteration_id = ?", it)
		}
	}
	if q := c.Query("q"); q != "" {
		like := "%" + q + "%"
		tx = tx.Where("title LIKE ? OR CAST(number AS TEXT) LIKE ?", like, like)
	}

	var total int64
	tx.Count(&total)

	var list []models.WorkItem
	tx.Session(&gorm.Session{}).Preload("Assignee").Preload("Creator").Preload("Iteration").
		Order("updated_at DESC").
		Find(&list)
	utils.OK(c, gin.H{"list": list, "total": total})
}

func (h *WorkItemHandler) Kanban(c *gin.Context) {
	pid := parseUintParam(c, "id")
	if _, ok := h.P.requireMember(c, pid); !ok {
		return
	}
	tx := h.DB.Where("project_id = ?", pid)
	if t := c.Query("type"); t != "" {
		tx = tx.Where("type = ?", t)
	}
	if it := c.Query("iterationId"); it != "" && it != "0" {
		tx = tx.Where("iteration_id = ?", it)
	}
	var list []models.WorkItem
	tx.Preload("Assignee").Preload("Iteration").Order("updated_at DESC").Find(&list)

	board := map[string][]models.WorkItem{
		models.StatusTodo:       {},
		models.StatusInProgress: {},
		models.StatusTesting:    {},
		models.StatusDone:       {},
	}
	for _, item := range list {
		board[item.Status] = append(board[item.Status], item)
	}
	utils.OK(c, board)
}

func (h *WorkItemHandler) Create(c *gin.Context) {
	pid := parseUintParam(c, "id")
	if _, ok := h.P.requireMember(c, pid); !ok {
		return
	}
	var req workItemReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Title == "" {
		utils.BadRequest(c, "标题不能为空")
		return
	}
	if !validType(req.Type) {
		req.Type = models.TypeTask
	}
	status := req.Status
	if !validStatus(status) {
		status = models.StatusTodo
	}
	priority := req.Priority
	if priority == "" {
		priority = models.PriorityP2
	}
	assigneeID := req.AssigneeID
	if assigneeID != nil && *assigneeID == 0 {
		assigneeID = nil
	}
	iterationID := req.IterationID
	if iterationID != nil && *iterationID == 0 {
		iterationID = nil
	}
	item := models.WorkItem{
		ProjectID:   pid,
		Number:      nextNumber(h.DB, pid),
		Type:        req.Type,
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		Priority:    priority,
		AssigneeID:  assigneeID,
		IterationID: iterationID,
		ParentID:    req.ParentID,
		CreatorID:   middleware.CurrentUserID(c),
	}
	if err := h.DB.Create(&item).Error; err != nil {
		utils.ServerError(c, "创建失败")
		return
	}
	item, _ = h.load(item.ID)
	utils.OK(c, item)
}

func (h *WorkItemHandler) Get(c *gin.Context) {
	id := parseUintParam(c, "id")
	item, err := h.load(id)
	if err != nil {
		utils.NotFound(c, "工作项不存在")
		return
	}
	if _, ok := h.P.requireMember(c, item.ProjectID); !ok {
		return
	}
	utils.OK(c, item)
}

func (h *WorkItemHandler) Update(c *gin.Context) {
	id := parseUintParam(c, "id")
	item, err := h.load(id)
	if err != nil {
		utils.NotFound(c, "工作项不存在")
		return
	}
	if _, ok := h.P.requireMember(c, item.ProjectID); !ok {
		return
	}
	var req workItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" || c.Request.Method == "PUT" {
		updates["description"] = req.Description
	}
	if validType(req.Type) {
		updates["type"] = req.Type
	}
	if validStatus(req.Status) {
		updates["status"] = req.Status
	}
	if req.Priority != "" {
		updates["priority"] = req.Priority
	}
	if req.AssigneeID != nil {
		if *req.AssigneeID == 0 {
			updates["assignee_id"] = nil
		} else {
			updates["assignee_id"] = *req.AssigneeID
		}
	}
	if req.IterationID != nil {
		if *req.IterationID == 0 {
			updates["iteration_id"] = nil
		} else {
			updates["iteration_id"] = *req.IterationID
		}
	}
	if len(updates) == 0 {
		utils.OK(c, item)
		return
	}
	h.DB.Model(&models.WorkItem{}).Where("id = ?", id).Updates(updates)
	item, _ = h.load(id)
	utils.OK(c, item)
}

func (h *WorkItemHandler) PatchStatus(c *gin.Context) {
	id := parseUintParam(c, "id")
	item, err := h.load(id)
	if err != nil {
		utils.NotFound(c, "工作项不存在")
		return
	}
	if _, ok := h.P.requireMember(c, item.ProjectID); !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || !validStatus(req.Status) {
		utils.BadRequest(c, "无效的状态")
		return
	}
	h.DB.Model(&models.WorkItem{}).Where("id = ?", id).Update("status", req.Status)
	item, _ = h.load(id)
	utils.OK(c, item)
}

func (h *WorkItemHandler) Delete(c *gin.Context) {
	id := parseUintParam(c, "id")
	item, err := h.load(id)
	if err != nil {
		utils.NotFound(c, "工作项不存在")
		return
	}
	if _, ok := h.P.requireMember(c, item.ProjectID); !ok {
		return
	}
	h.DB.Where("work_item_id = ?", id).Delete(&models.Comment{})
	h.DB.Delete(&models.WorkItem{}, id)
	utils.OK(c, gin.H{"ok": true})
}

type CommentHandler struct {
	DB *gorm.DB
	P  *ProjectHandler
}

func (h *CommentHandler) List(c *gin.Context) {
	wid := parseUintParam(c, "id")
	var item models.WorkItem
	if err := h.DB.First(&item, wid).Error; err != nil {
		utils.NotFound(c, "工作项不存在")
		return
	}
	if _, ok := h.P.requireMember(c, item.ProjectID); !ok {
		return
	}
	var list []models.Comment
	h.DB.Where("work_item_id = ?", wid).Preload("User").Order("id ASC").Find(&list)
	utils.OK(c, list)
}

func (h *CommentHandler) Create(c *gin.Context) {
	wid := parseUintParam(c, "id")
	var item models.WorkItem
	if err := h.DB.First(&item, wid).Error; err != nil {
		utils.NotFound(c, "工作项不存在")
		return
	}
	if _, ok := h.P.requireMember(c, item.ProjectID); !ok {
		return
	}
	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Content == "" {
		utils.BadRequest(c, "评论内容不能为空")
		return
	}
	cm := models.Comment{
		WorkItemID: wid,
		UserID:     middleware.CurrentUserID(c),
		Content:    req.Content,
	}
	if err := h.DB.Create(&cm).Error; err != nil {
		utils.ServerError(c, "发表评论失败")
		return
	}
	h.DB.Preload("User").First(&cm, cm.ID)
	utils.OK(c, cm)
}
