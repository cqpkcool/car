package model

import (
	"strconv"
)

// RoleQuery 角色查询参数
type RoleQuery struct {
	RoleName string `form:"roleName"`             // 角色名称
	RoleCode string `form:"roleCode"`             // 角色编码
	Status   *int   `form:"status"`               // 状态
	Page     int    `form:"page,default=1"`       // 页码
	PageSize int    `form:"page_size,default=10"` // 每页数量
}

// GetPage 获取页码，默认第1页
func (q *RoleQuery) GetPage() int {
	if q.Page <= 0 {
		return 1
	}
	return q.Page
}

// GetPageSize 获取每页数量，默认10条
func (q *RoleQuery) GetPageSize() int {
	if q.PageSize <= 0 {
		return 10
	}
	return q.PageSize
}

// SetStatus 设置状态值
func (q *RoleQuery) SetStatus(status string) {
	if status == "" {
		q.Status = nil
		return
	}

	// 尝试将字符串转换为整数
	if val, err := strconv.Atoi(status); err == nil {
		q.Status = &val
	} else {
		q.Status = nil
	}
}
