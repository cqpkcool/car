package controller

import (
	"encoding/json"
	"log"
	"math/rand"
	"mbs/config"
	"mbs/internal/database"
	"mbs/internal/module/system/user/model"
	"mbs/internal/module/system/user/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// UserController 用户控制器
type UserController struct {
	userService *service.UserService
}

// NewUserController 创建用户控制器并初始化路由
func NewUserController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *UserController {
	ctrl := &UserController{
		userService: service.NewUserService(database.GetDB(), config.GetConfig()),
	}

	// 视图路由组
	viewGroup := viewRouter.Group("/sysuser")
	{
		viewGroup.GET("/index", ctrl.UserPage)
		viewGroup.GET("/add", ctrl.AddUserPage)
		viewGroup.GET("/edit", ctrl.EditUserPage)
	}

	// API路由组
	apiGroup := systemRouter.Group("/sysuser")
	{
		apiGroup.GET("/list", ctrl.GetUserList)
		apiGroup.POST("/create", ctrl.CreateUser)
		apiGroup.PUT("/update", ctrl.UpdateUser)
		apiGroup.DELETE("/delete/:id", ctrl.DeleteUser)
		apiGroup.POST("/reset-password/:id", ctrl.ResetPassword)
		apiGroup.POST("/change-password", ctrl.ChangePassword)
		apiGroup.GET("/info", ctrl.GetUserInfo)
		apiGroup.GET("/info/:id", ctrl.GetUserById)
	}

	return ctrl
}

// @Summary 获取当前登录用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=model.User} "成功"
// @Failure 401 {object} response.Response "未授权"
// @Router /user/info [get]
func (uc *UserController) GetUserInfo(ctx *gin.Context) {
	// 使用公用函数获取用户ID
	userId := convert.GetContextInt64(ctx, "user_id")
	if userId == -1 {
		response.ErrorWithCode(ctx, http.StatusUnauthorized, "未找到用户信息")
		return
	}

	// 获取完整的用户信息
	user, err := uc.userService.GetUserById(userId)
	if err != nil {
		log.Printf("获取用户信息失败: %v", err)
		response.ErrorWithCode(ctx, http.StatusInternalServerError, "获取用户信息失败")
		return
	}

	userInfo := map[string]interface{}{
		"user_id":   user.ID,
		"username":  user.Username,
		"real_name": user.RealName,
		"email":     user.Email,
		"mobile":    user.Mobile,
		"tenant_id": user.TenantID,
		"status":    user.Status,
	}

	response.Success(ctx, userInfo)
}

// @Summary 获取用户列表
// @Description 获取用户列表，支持分页和条件查询
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param username query string false "用户名"
// @Param realName query string false "真实姓名"
// @Param mobile query string false "手机号"
// @Param status query int false "状态"
// @Success 200 {object} response.Response{data=[]model.User} "成功"
// @Router /user/list [get]
func (uc *UserController) GetUserList(ctx *gin.Context) {
	// 获取查询参数
	query := &model.UserQuery{}
	if err := ctx.ShouldBindQuery(query); err != nil {
		response.Error(ctx, "参数错误")
		return
	}

	// 特殊处理status参数
	statusStr := ctx.Query("status")
	if statusStr == "" {
		query.Status = nil
	}

	users, total, err := uc.userService.List(query)
	if err != nil {
		response.Error(ctx, "获取用户列表失败")
		return
	}

	response.Success(ctx, gin.H{
		"list":  users,
		"total": total,
	})
}

// @Summary 创建用户
// @Description 创建新用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param user body model.UserCreate true "用户信息"
// @Success 200 {object} response.Response "成功"
// @Router /user/create [post]
func (uc *UserController) CreateUser(ctx *gin.Context) {
	var userCreate model.UserCreate
	if err := ctx.ShouldBindJSON(&userCreate); err != nil {
		response.Error(ctx, "参数错误")
		return
	}

	// 进行额外的参数验证
	if userCreate.Username == "" {
		response.Error(ctx, "用户名不能为空")
		return
	}

	if len(userCreate.Username) < 3 {
		response.Error(ctx, "用户名不能少于3个字符")
		return
	}

	if userCreate.Password == "" {
		response.Error(ctx, "密码不能为空")
		return
	}

	if len(userCreate.Password) < 6 {
		response.Error(ctx, "密码不能少于6个字符")
		return
	}

	user := &model.User{
		Username:  userCreate.Username,
		Password:  userCreate.Password,
		RealName:  userCreate.RealName,
		Email:     userCreate.Email,
		Mobile:    userCreate.Mobile,
		Status:    userCreate.Status,
		DiskQuota: userCreate.DiskQuota,
		RoleIDs:   userCreate.RoleIDs,
	}

	err := uc.userService.Create(user)
	if err != nil {
		response.Error(ctx, err.Error())
		return
	}

	response.Success(ctx, nil)
}

// @Summary 更新用户
// @Description 更新用户信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param user body model.UserUpdate true "用户信息"
// @Success 200 {object} response.Response "成功"
// @Router /user/update [put]
func (uc *UserController) UpdateUser(ctx *gin.Context) {
	// 先读取原始请求体
	var requestBody map[string]interface{}
	if err := ctx.ShouldBindJSON(&requestBody); err != nil {
		response.Error(ctx, "参数错误")
		return
	}

	// 将map转换为json字节
	jsonBytes, err := json.Marshal(requestBody)
	if err != nil {
		response.Error(ctx, "参数处理错误")
		return
	}

	// 将json字节解析到结构体
	var userUpdate model.UserUpdate
	if err := json.Unmarshal(jsonBytes, &userUpdate); err != nil {
		response.Error(ctx, "参数错误")
		return
	}

	// 创建一个map来存储需要更新的字段
	updates := make(map[string]interface{})

	// 根据请求体中是否包含字段来决定是否更新
	if _, exists := requestBody["real_name"]; exists {
		updates["real_name"] = userUpdate.RealName
	}
	if _, exists := requestBody["email"]; exists {
		updates["email"] = userUpdate.Email
	}
	if _, exists := requestBody["mobile"]; exists {
		updates["mobile"] = userUpdate.Mobile
	}
	if _, exists := requestBody["status"]; exists {
		updates["status"] = userUpdate.Status
	}
	if _, exists := requestBody["disk_quota"]; exists {
		updates["disk_quota"] = userUpdate.DiskQuota
	}
	if _, exists := requestBody["role_ids"]; exists && len(userUpdate.RoleIDs) > 0 {
		updates["role_ids"] = userUpdate.RoleIDs
	}

	err = uc.userService.UpdateFields(userUpdate.ID, updates)
	if err != nil {
		response.Error(ctx, err.Error())
		return
	}

	response.Success(ctx, nil)
}

// @Summary 删除用户
// @Description 删除指定用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response "成功"
// @Router /user/delete/{id} [delete]
func (uc *UserController) DeleteUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Error(ctx, "参数错误")
		return
	}

	err = uc.userService.Delete(uint(id))
	if err != nil {
		response.Error(ctx, err.Error())
		return
	}

	response.Success(ctx, nil)
}

// @Summary 重置用户密码
// @Description 重置指定用户的密码
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response "成功"
// @Router /user/reset-password/{id} [post]
func (uc *UserController) ResetPassword(ctx *gin.Context) {
	id := ctx.Param("id")
	userId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"code": 1, "msg": "用户ID格式错误"})
		return
	}

	// 生成8位随机密码，包含数字、大小写字母
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	length := 8
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	newPassword := string(b)

	// 重置密码
	err = uc.userService.UpdatePassword(userId, newPassword)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	response.Success(ctx, newPassword)
}

// ChangePassword 修改当前登录用户密码
func (uc *UserController) ChangePassword(ctx *gin.Context) {
	// 使用公用函数获取用户ID
	userId := convert.GetContextInt64(ctx, "user_id")
	if userId == -1 {
		response.ErrorWithCode(ctx, http.StatusUnauthorized, "未找到用户信息")
		return
	}

	// 解析请求体
	var req struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, "参数错误")
		return
	}
	if req.OldPassword == "" || req.NewPassword == "" {
		response.Error(ctx, "原密码和新密码不能为空")
		return
	}
	if len(req.NewPassword) < 6 {
		response.Error(ctx, "新密码不能少于6个字符")
		return
	}

	// 查询用户并校验旧密码
	user, err := uc.userService.GetUserById(userId)
	if err != nil || user == nil {
		response.Error(ctx, "用户不存在")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		response.Error(ctx, "原密码不正确")
		return
	}

	// 更新密码
	if err := uc.userService.UpdatePassword(userId, req.NewPassword); err != nil {
		response.Error(ctx, err.Error())
		return
	}

	response.Success(ctx, nil)
}

// UserPage 渲染用户管理页面
func (uc *UserController) UserPage(ctx *gin.Context) {
	permission, err := database.GetPermission(ctx)
	if err != nil {
		response.Error(ctx, err.Error())
		return
	}
	ctx.HTML(http.StatusOK, "user.html", permission)
}

// AddUserPage 渲染新增用户页面
func (uc *UserController) AddUserPage(ctx *gin.Context) {
	permission, err := database.GetPermission(ctx)
	if err != nil {
		response.Error(ctx, err.Error())
		return
	}
	ctx.HTML(http.StatusOK, "add_user.html", permission)
}

// EditUserPage 渲染编辑用户页面
func (uc *UserController) EditUserPage(ctx *gin.Context) {
	permission, err := database.GetPermission(ctx)
	if err != nil {
		response.Error(ctx, err.Error())
		return
	}
	ctx.HTML(http.StatusOK, "edit_user.html", permission)
}

// GetUserById 获取指定用户信息
func (uc *UserController) GetUserById(ctx *gin.Context) {
	// 从路径参数获取用户ID
	idStr := ctx.Param("id")
	if idStr == "" {
		response.Error(ctx, "用户ID不能为空")
		return
	}

	// 将字符串ID转换为int64
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(ctx, "用户ID格式错误")
		return
	}

	if id <= 0 {
		response.Error(ctx, "用户ID无效")
		return
	}

	user, err := uc.userService.GetUserById(id)
	if err != nil {
		response.Error(ctx, "获取用户信息失败")
		return
	}

	if user == nil {
		response.Error(ctx, "用户不存在")
		return
	}

	response.Success(ctx, user)
}
