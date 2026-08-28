package models

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Password  string    `json:"-" gorm:"not null"`
	Nickname  string    `json:"nickname" gorm:"size:64;not null"`
	Email     string    `json:"email" gorm:"size:128"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Project struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Description string    `json:"description" gorm:"size:1024"`
	OwnerID     uint      `json:"ownerId" gorm:"not null;index"`
	Owner       *User     `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ProjectMember struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ProjectID uint      `json:"projectId" gorm:"uniqueIndex:idx_proj_user;not null"`
	UserID    uint      `json:"userId" gorm:"uniqueIndex:idx_proj_user;not null"`
	Role      string    `json:"role" gorm:"size:16;not null;default:member"` // owner, admin, member
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt time.Time `json:"createdAt"`
}

type Iteration struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ProjectID uint      `json:"projectId" gorm:"index;not null"`
	Name      string    `json:"name" gorm:"size:128;not null"`
	Goal      string    `json:"goal" gorm:"size:512"`
	StartDate string    `json:"startDate" gorm:"size:16"`
	EndDate   string    `json:"endDate" gorm:"size:16"`
	Status    string    `json:"status" gorm:"size:16;not null;default:planning"` // planning, active, closed
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

const (
	TypeStory = "story"
	TypeTask  = "task"
	TypeBug   = "bug"

	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusTesting    = "testing"
	StatusDone       = "done"

	PriorityP0 = "P0"
	PriorityP1 = "P1"
	PriorityP2 = "P2"
	PriorityP3 = "P3"
)

type WorkItem struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	ProjectID   uint       `json:"projectId" gorm:"index;not null"`
	Number      int        `json:"number" gorm:"not null"`
	IterationID *uint      `json:"iterationId"`
	Iteration   *Iteration `json:"iteration,omitempty" gorm:"foreignKey:IterationID"`
	Type        string     `json:"type" gorm:"size:16;not null;index"`
	Title       string     `json:"title" gorm:"size:256;not null"`
	Description string     `json:"description" gorm:"type:text"`
	Status      string     `json:"status" gorm:"size:16;not null;default:todo;index"`
	Priority    string     `json:"priority" gorm:"size:8;not null;default:P2"`
	AssigneeID  *uint      `json:"assigneeId"`
	Assignee    *User      `json:"assignee,omitempty" gorm:"foreignKey:AssigneeID"`
	CreatorID   uint       `json:"creatorId" gorm:"not null"`
	Creator     *User      `json:"creator,omitempty" gorm:"foreignKey:CreatorID"`
	ParentID    *uint      `json:"parentId"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type Comment struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	WorkItemID uint      `json:"workItemId" gorm:"index;not null"`
	UserID     uint      `json:"userId" gorm:"not null"`
	User       *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Content    string    `json:"content" gorm:"type:text;not null"`
	CreatedAt  time.Time `json:"createdAt"`
}

type DashboardStats struct {
	StoryTotal      int64            `json:"storyTotal"`
	TaskTotal       int64            `json:"taskTotal"`
	BugTotal        int64            `json:"bugTotal"`
	Todo            int64            `json:"todo"`
	InProgress      int64            `json:"inProgress"`
	Testing         int64            `json:"testing"`
	Done            int64            `json:"done"`
	MyAssigned      int64            `json:"myAssigned"`
	ByTypeStatus    map[string]int64 `json:"byTypeStatus"`
	RecentWorkItems []WorkItem       `json:"recentWorkItems"`
}
