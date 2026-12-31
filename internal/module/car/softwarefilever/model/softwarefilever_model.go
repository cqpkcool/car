package model

import (
	"time"
)

// Softwarefilever软件版本
type Softwarefilever struct {
	SoftwareName     string     `json:"softwareName" gorm:"column:SoftwareName;primaryKey;comment:软件名称;"`
	Name             string     `json:"name" gorm:"column:Name;comment:名称;"`
	SoftwareFile     []byte     `json:"softwareFile" gorm:"column:SoftwareFile;comment:文件;type:longblob"`
	SoftwareFileName string     `json:"softwareFileName" gorm:"column:SoftwareFileName;comment:软件文件名称;"`
	Softwarever      string     `json:"softwarever" gorm:"column:Softwarever;comment:该exe的版本;"`
	Instructions     string     `json:"instructions" gorm:"column:Instructions;comment:说明;"`
	Datetime         *time.Time `json:"datetime" gorm:"column:Datetime;comment:时间;type:date"`
}

// Softwarefilever软件版本
func (Softwarefilever) TableName() string {
	return "softwarefilever"
}
