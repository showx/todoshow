package database

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"todoshow/models"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(dbPath string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(
		&models.User{},
		&models.Project{},
		&models.ProjectMember{},
		&models.Iteration{},
		&models.WorkItem{},
		&models.Comment{},
	); err != nil {
		return nil, err
	}
	if err := seed(db); err != nil {
		return nil, err
	}
	return db, nil
}

func hash(password string) string {
	b, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b)
}

func seed(db *gorm.DB) error {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	admin := models.User{Username: "admin", Password: hash("admin123"), Nickname: "管理员", Email: "admin@todoshow.local"}
	zhang := models.User{Username: "zhangsan", Password: hash("123456"), Nickname: "张三", Email: "zhangsan@todoshow.local"}
	li := models.User{Username: "lisi", Password: hash("123456"), Nickname: "李四", Email: "lisi@todoshow.local"}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	if err := db.Create(&zhang).Error; err != nil {
		return err
	}
	if err := db.Create(&li).Error; err != nil {
		return err
	}

	project := models.Project{
		Name:        "示例产品",
		Description: "这是一个演示项目，包含需求、任务、缺陷和迭代，帮助你快速熟悉 TodoShow。",
		OwnerID:     admin.ID,
	}
	if err := db.Create(&project).Error; err != nil {
		return err
	}

	members := []models.ProjectMember{
		{ProjectID: project.ID, UserID: admin.ID, Role: "owner"},
		{ProjectID: project.ID, UserID: zhang.ID, Role: "admin"},
		{ProjectID: project.ID, UserID: li.ID, Role: "member"},
	}
	if err := db.Create(&members).Error; err != nil {
		return err
	}

	now := time.Now()
	iter := models.Iteration{
		ProjectID: project.ID,
		Name:      "Sprint 1",
		Goal:      "完成用户登录与待办核心流程",
		StartDate: now.Format("2006-01-02"),
		EndDate:   now.AddDate(0, 0, 14).Format("2006-01-02"),
		Status:    "active",
	}
	iter2 := models.Iteration{
		ProjectID: project.ID,
		Name:      "Sprint 2",
		Goal:      "看板与迭代统计",
		StartDate: now.AddDate(0, 0, 15).Format("2006-01-02"),
		EndDate:   now.AddDate(0, 0, 28).Format("2006-01-02"),
		Status:    "planning",
	}
	if err := db.Create(&iter).Error; err != nil {
		return err
	}
	if err := db.Create(&iter2).Error; err != nil {
		return err
	}

	aid := admin.ID
	zid := zhang.ID
	lid := li.ID
	iterID := iter.ID

	items := []models.WorkItem{
		{ProjectID: project.ID, Number: 1, IterationID: &iterID, Type: models.TypeStory, Title: "用户可以注册并登录系统", Description: "支持用户名密码注册、登录，JWT 鉴权。", Status: models.StatusDone, Priority: models.PriorityP0, AssigneeID: &aid, CreatorID: aid},
		{ProjectID: project.ID, Number: 2, IterationID: &iterID, Type: models.TypeStory, Title: "项目空间与成员管理", Description: "创建项目、邀请成员、按角色协作。", Status: models.StatusInProgress, Priority: models.PriorityP0, AssigneeID: &zid, CreatorID: aid},
		{ProjectID: project.ID, Number: 3, IterationID: &iterID, Type: models.TypeStory, Title: "工作项支持需求/任务/缺陷", Description: "统一工作项模型，按类型筛选。", Status: models.StatusTodo, Priority: models.PriorityP1, AssigneeID: &lid, CreatorID: aid},
		{ProjectID: project.ID, Number: 4, IterationID: &iterID, Type: models.TypeTask, Title: "实现看板拖拽改状态", Description: "看板列：未开始 / 进行中 / 测试中 / 已完成。", Status: models.StatusInProgress, Priority: models.PriorityP1, AssigneeID: &zid, CreatorID: zhang.ID},
		{ProjectID: project.ID, Number: 5, IterationID: &iterID, Type: models.TypeTask, Title: "工作项详情与评论", Description: "右侧抽屉展示详情，支持评论。", Status: models.StatusTesting, Priority: models.PriorityP2, AssigneeID: &lid, CreatorID: zhang.ID},
		{ProjectID: project.ID, Number: 6, IterationID: &iterID, Type: models.TypeBug, Title: "列表筛选后分页条数不正确", Description: "切换状态筛选后 total 未刷新。", Status: models.StatusTodo, Priority: models.PriorityP1, AssigneeID: &zid, CreatorID: li.ID},
		{ProjectID: project.ID, Number: 7, Type: models.TypeBug, Title: "未登录访问接口未统一返回 401", Description: "部分接口返回 500。", Status: models.StatusDone, Priority: models.PriorityP2, AssigneeID: &aid, CreatorID: li.ID},
		{ProjectID: project.ID, Number: 8, IterationID: &iter2.ID, Type: models.TypeStory, Title: "迭代燃尽与统计看板", Description: "按迭代查看完成情况。", Status: models.StatusTodo, Priority: models.PriorityP2, AssigneeID: &lid, CreatorID: aid},
	}
	if err := db.Create(&items).Error; err != nil {
		return err
	}

	comments := []models.Comment{
		{WorkItemID: items[1].ID, UserID: zhang.ID, Content: "成员邀请接口已完成，前端表单还在联调。"},
		{WorkItemID: items[1].ID, UserID: admin.ID, Content: "优先保证 owner 不能被移除。"},
		{WorkItemID: items[3].ID, UserID: zhang.ID, Content: "拖拽后会调用 PATCH 更新 status。"},
	}
	if err := db.Create(&comments).Error; err != nil {
		return err
	}

	fmt.Println("已写入演示数据：admin / admin123")
	return nil
}
