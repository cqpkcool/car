package service

import (
	"errors"
	"mbs/config"
	"mbs/internal/module/system/user/model"
	"time"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db     *gorm.DB
	config *config.Config
}

// LoginRequest 登录请求参数
type LoginRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Captcha   string `json:"captcha"`
	CaptchaId string `json:"captchaId"`
}

// LoginResponse 登录响应参数
type LoginResponse struct {
	Token string `json:"token"`
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB, cfg *config.Config) *UserService {
	return &UserService{
		db:     db,
		config: cfg,
	}
}

// Login 用户登录
func (s *UserService) Login(req *LoginRequest) (*LoginResponse, error) {
	// 2. 查询用户
	user, err := s.GetUserByUsername(req.Username)
	if err != nil || user == nil {
		return nil, errors.New("用户不存在")
	}

	// 3.1 检查是否绑定角色
	var roleCount int64
	if err := s.db.Model(&model.UserRole{}).Where("user_id = ?", user.ID).Count(&roleCount).Error; err != nil {
		return nil, errors.New("查询用户角色失败")
	}
	if roleCount == 0 {
		return nil, errors.New("未分配角色，请联系管理员")
	}

	// 3. 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("密码错误")
	}

	// 1. 验证验证码
	/*if !s.verifyCaptcha(req.CaptchaId, req.Captcha) {
		return nil, errors.New("验证码错误")
	}*/
	// 4. 生成JWT Token
	token, err := s.generateToken(user)
	if err != nil {
		return nil, errors.New("生成token失败")
	}

	return &LoginResponse{
		Token: token,
	}, nil
}

// verifyCaptcha 验证验证码
func (s *UserService) verifyCaptcha(captchaId, captcha string) bool {
	return VerifyCaptcha(captchaId, captcha)
}

// generateToken 生成JWT token
func (s *UserService) generateToken(user *model.User) (string, error) {
	// 从配置文件中读取JWT密钥
	jwtSecret := []byte(s.config.JWT.Secret)

	// 从配置中获取过期时间（秒）
	expireTime := time.Duration(s.config.JWT.Expire) * time.Second

	// 创建JWT声明
	claims := jwt.MapClaims{
		"user_id":   user.ID,
		"username":  user.Username,
		"tenant_id": user.TenantID,
		"exp":       time.Now().Add(expireTime).Unix(), // 使用配置的过期时间
	}
	// 创建token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名token
	return token.SignedString(jwtSecret)
}

// GetUserByUsername 根据用户名获取用户信息
func (s *UserService) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	if err := s.db.Where("username = ? and status=1", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	// 加载用户角色ID
	// var roleIDs []uint
	// if err := s.db.Model(&model.UserRole{}).Where("user_id = ?", user.ID).Pluck("role_id", &roleIDs).Error; err != nil {
	// 	return nil, err
	// }
	// user.RoleIDs = roleIDs

	return &user, nil
}

// GetUserById 根据ID获取用户信息
func (s *UserService) GetUserById(id int64) (*model.User, error) {
	var user model.User
	result := s.db.First(&user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}

	// 加载用户角色
	var userRoles []model.UserRole
	if err := s.db.Where("user_id = ?", id).Find(&userRoles).Error; err != nil {
		return nil, err
	}

	// 提取角色ID
	roleIDs := make([]uint, len(userRoles))
	for i, ur := range userRoles {
		roleIDs[i] = ur.RoleID
	}
	user.RoleIDs = roleIDs

	return &user, nil
}

// List 获取用户列表
func (s *UserService) List(query *model.UserQuery) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	db := s.db.Model(&model.User{})

	// 添加查询条件
	if query.Username != "" {
		db = db.Where("username LIKE ?", "%"+query.Username+"%")
	}
	if query.RealName != "" {
		db = db.Where("real_name LIKE ?", "%"+query.RealName+"%")
	}
	if query.Mobile != "" {
		db = db.Where("mobile LIKE ?", "%"+query.Mobile+"%")
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	if err := db.Offset(offset).Limit(query.PageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// Create 创建用户
func (s *UserService) Create(user *model.User) error {
	// 检查用户名是否已存在
	existingUser, err := s.GetUserByUsername(user.Username)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return errors.New("用户名已存在")
	}

	// 如果没有设置磁盘配额，使用默认值1GB
	if user.DiskQuota == 0 {
		user.DiskQuota = 1073741824 // 1GB = 1024 * 1024 * 1024 bytes
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)

	// 事务：创建用户并写入用户角色关联
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		if len(user.RoleIDs) > 0 {
			userRoles := make([]model.UserRole, 0, len(user.RoleIDs))
			for _, roleID := range user.RoleIDs {
				userRoles = append(userRoles, model.UserRole{UserID: user.ID, RoleID: roleID})
			}
			if err := tx.Create(&userRoles).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// Update 更新用户
func (s *UserService) Update(user *model.User) error {
	// 开启事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 更新用户基本信息
		if err := tx.Model(user).Updates(user).Error; err != nil {
			return err
		}
		// 删除原有的角色关系
		if err := tx.Where("user_id = ?", user.ID).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		// 如果提供了角色信息，更新用户角色关系
		if len(user.RoleIDs) > 0 {
			// 创建新的角色关系
			userRoles := make([]model.UserRole, len(user.RoleIDs))
			for i, roleID := range user.RoleIDs {
				userRoles[i] = model.UserRole{
					UserID: user.ID,
					RoleID: roleID,
				}
			}
			if err := tx.Create(&userRoles).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// Delete 删除用户
func (s *UserService) Delete(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&model.User{}, id).Error; err != nil {
			return err
		}
		return nil
	})
}

// UpdatePassword 更新用户密码
func (s *UserService) UpdatePassword(id int64, newPassword string) error {
	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.db.Model(&model.User{}).Where("id = ?", id).Update("password", string(hashedPassword)).Error
}

// GetUserCount 获取用户总数
func (s *UserService) GetUserCount() (int64, error) {
	var count int64
	err := s.db.Model(&model.User{}).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

// UpdateFields 更新用户指定字段
func (s *UserService) UpdateFields(id uint, updates map[string]interface{}) error {
	// 开启事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 删除原有的角色关系
		if err := tx.Where("user_id = ?", id).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		// 如果有角色ID更新
		if roleIDs, ok := updates["role_ids"]; ok {
			delete(updates, "role_ids") // 从updates中删除role_ids，因为它不是用户表的字段
			// 创建新的角色关系
			roleIDsSlice := roleIDs.([]uint)
			userRoles := make([]model.UserRole, len(roleIDsSlice))
			for i, roleID := range roleIDsSlice {
				userRoles[i] = model.UserRole{
					UserID: id,
					RoleID: roleID,
				}
			}
			if err := tx.Create(&userRoles).Error; err != nil {
				return err
			}
		}

		// 如果还有其他字段需要更新
		if len(updates) > 0 {
			if err := tx.Model(&model.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
