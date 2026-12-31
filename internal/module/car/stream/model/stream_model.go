package model

import (
"time"

)

//  Stream数据流
type Stream struct {

	Id         *int     `json:"id" gorm:"column:ID;primaryKey;comment:序号;"`
	Ecutype         string     `json:"ecutype" gorm:"column:ECUtype;primaryKey;comment:ECU类型;"`
	Ecuname         string     `json:"ecuname" gorm:"column:ECUName;primaryKey;comment:ECU名称;"`
	Pcode         string     `json:"pcode" gorm:"column:PCode;primaryKey;comment:代码;"`
	Pname         string     `json:"pname" gorm:"column:PName;comment:名称;"`
	Punit         string     `json:"punit" gorm:"column:PUnit;comment:单位;"`
	PcommandType         string     `json:"pcommandType" gorm:"column:PCommandType;comment:类型;"`
	Pcommand         string     `json:"pcommand" gorm:"column:PCommand;comment:命令;"`
	Pformula         string     `json:"pformula" gorm:"column:PFormula;comment:公式;"`
	Plower         string     `json:"plower" gorm:"column:PLower;comment:最小值;"`
	Pupper         string     `json:"pupper" gorm:"column:PUpper;comment:最大值;"`
	Pselect         string     `json:"pselect" gorm:"column:PSelect;comment:是否选择;"`
	Pdefault         string     `json:"pdefault" gorm:"column:PDefault;comment:默认;"`
	Pcheck         string     `json:"pcheck" gorm:"column:PCheck;comment:是否检测;"`
	MaskFromV2         *time.Time     `json:"maskFromV2" gorm:"column:_MASK_FROM_V2;comment:同步时间;type:date"`
}

// Stream数据流
func (Stream) TableName() string {
	return "stream"
}
