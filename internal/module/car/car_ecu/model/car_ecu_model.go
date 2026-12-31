package model

import (
	"time"
)

// CarEcu控制器
type CarEcu struct {
	Id       *int       `json:"id" gorm:"column:id;primaryKey;autoIncrement;comment:序号;"`
	TypeCode string     `json:"typeCode" gorm:"column:TYPE_CODE;comment:车型系列;"`
	Ecutype  string     `json:"ecutype" gorm:"column:ECUType;comment:控制器;"`
	Ecuname  string     `json:"ecuname" gorm:"column:ECUName;comment:控制器;"`
	Sort     *int       `json:"sort" gorm:"column:sort;comment:排序;"`
	AddId    *int       `json:"addId" gorm:"column:add_id;comment:添加序号;"`
	AddTime  *time.Time `json:"addTime" gorm:"column:add_time;comment:添加时间;type:date"`
}

// CarEcu控制器
func (CarEcu) TableName() string {
	return "car_ecu"
}
