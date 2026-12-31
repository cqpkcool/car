package model

import (
	"time"
)

// CarLogfile日志文件
type CarLogfile struct {
	Id          *int       `json:"id" gorm:"column:id;primaryKey;comment:标识符;"`
	FileName    string     `json:"fileName" gorm:"column:file_name;comment:文件名;"`
	FilePath    string     `json:"filePath" gorm:"column:file_path;comment:路径;"`
	FileSize    *int64     `json:"fileSize" gorm:"column:file_size;comment:大小;"`
	CreatedAt   *time.Time `json:"createdAt" gorm:"column:created_at;comment:创建时间;type:date"`
	ModifiedAt  *time.Time `json:"modifiedAt" gorm:"column:modified_at;comment:修改时间;type:date"`
	FileType    string     `json:"fileType" gorm:"column:file_type;comment:类型;"`
	Description string     `json:"description" gorm:"column:description;comment:描述;"`
}

// CarLogfile日志文件
func (CarLogfile) TableName() string {
	return "car_logfile"
}
