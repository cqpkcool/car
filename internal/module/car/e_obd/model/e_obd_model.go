package model

import (
	"time"
)

// EObdOBD信息
type EObd struct {
	Id                *int       `json:"id" gorm:"column:ID;primaryKey;comment:序号;"`
	EiFlagId          *int       `json:"eiFlagId" gorm:"column:EI_FLAG_ID;comment:子ID;"`
	VinCode           string     `json:"vinCode" gorm:"column:VIN_CODE;primaryKey;comment:VIN码;"`
	TypeCode          string     `json:"typeCode" gorm:"column:TYPE_CODE;comment:车型系列;"`
	CarCode           string     `json:"carCode" gorm:"column:CAR_CODE;comment:车型型号;"`
	OptionCode        string     `json:"optionCode" gorm:"column:OPTION_CODE;comment:车型状态;"`
	AttributeCode     string     `json:"attributeCode" gorm:"column:ATTRIBUTE_CODE;comment:定制编码;"`
	EvalCommunication string     `json:"evalCommunication" gorm:"column:EVAL_COMMUNICATION;comment:通讯结果;"`
	Obd               *int       `json:"obd" gorm:"column:OBD;comment:OBD类型;"`
	Odo               string     `json:"odo" gorm:"column:ODO;comment:里程;"`
	Ecalid            string     `json:"ecalid" gorm:"column:ECALID;comment:CALID码;"`
	Ecvn              string     `json:"ecvn" gorm:"column:ECVN;comment:CVN码;"`
	Acalid            string     `json:"acalid" gorm:"column:ACALID;comment:预留;"`
	Acvn              string     `json:"acvn" gorm:"column:ACVN;comment:预留;"`
	Ocalid            string     `json:"ocalid" gorm:"column:OCALID;comment:预留;"`
	Ocvn              string     `json:"ocvn" gorm:"column:OCVN;comment:预留;"`
	EvalObdFlag       string     `json:"evalObdFlag" gorm:"column:EVAL_OBD_FLAG;comment:检测结果;"`
	Operator          string     `json:"operator" gorm:"column:OPERATOR;comment:操作员;"`
	Machinenumber     string     `json:"machinenumber" gorm:"column:MACHINENUMBER;comment:设备号;"`
	Testtime          *time.Time `json:"testtime" gorm:"column:TESTTIME;comment:测试时间;type:date"`
	UploadDate        *time.Time `json:"uploadDate" gorm:"column:UPLOAD_DATE;comment:上传时间;type:date"`
	SyncFlag          *int8      `json:"syncFlag" gorm:"column:SYNC_FLAG;comment:同步标志;"`
	MesuploadFlag1    string     `json:"mesuploadFlag1" gorm:"column:MESUpload_Flag1;comment:MES上传标志;"`
}

// EObdOBD信息
func (EObd) TableName() string {
	return "e_obd"
}
