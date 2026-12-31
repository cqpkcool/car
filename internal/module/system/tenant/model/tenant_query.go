package model

// TenantQuery 租户查询参数
type TenantQuery struct {
	Page       int    `form:"page" json:"page" default:"1"`     // 页码
	PageSize   int    `form:"size" json:"size" default:"10"`    // 每页数量
	TenantName string `form:"tenantName" json:"tenantName"`     // 租户名称
	Status     int    `form:"status" json:"status" default:"1"` // 状态
}

// TenantIDRequest 租户ID请求参数
type TenantIDRequest struct {
	ID int64 `json:"id" binding:"required"` // 租户ID
}

// TenantCreateRequest 创建租户请求参数
type TenantCreateRequest struct {
	TenantName string `json:"TenantName" binding:"required"` // 租户名称
	Status     int    `json:"status"`                        // 状态(0:禁用,1:启用)
}

// TenantUpdateRequest 更新租户请求参数
type TenantUpdateRequest struct {
	ID         int64  `json:"id" binding:"required"`         // 租户ID
	TenantName string `json:"TenantName" binding:"required"` // 租户名称
	Status     int    `json:"status"`                        // 状态(0:禁用,1:启用)
}
