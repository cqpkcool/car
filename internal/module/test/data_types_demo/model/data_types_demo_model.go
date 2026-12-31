package model

import (
	"mbs/internal/utils/typ"
	"time"

	"github.com/goccy/go-json"
	"github.com/shopspring/decimal"
)

// DataTypesDemo数据类型的示例表
type DataTypesDemo struct {
	Id                    *int            `json:"id" gorm:"column:id;primaryKey;autoIncrement;comment:主键ID;"`
	TinyNum               *int8           `json:"tinyNum" gorm:"column:tiny_num;comment:小整数类型;"`
	SmallNum              *int16          `json:"smallNum" gorm:"column:small_num;comment:中等大小整数类型;"`
	MediumNum             *int32          `json:"mediumNum" gorm:"column:medium_num;comment:中型整数类型;"`
	BigNum                *int64          `json:"bigNum" gorm:"column:big_num;comment:大整数类型;"`
	FloatNum              *float32        `json:"floatNum" gorm:"column:float_num;comment:单精度浮点数类型;"`
	DoubleNum             *float64        `json:"doubleNum" gorm:"column:double_num;comment:双精度浮点数类型;"`
	DecimalNum            decimal.Decimal `json:"decimalNum" gorm:"column:decimal_num;comment:定点数类型;"`
	CharCol               string          `json:"charCol" gorm:"column:char_col;comment:固定长度字符串;"`
	VarcharCol            string          `json:"varcharCol" gorm:"column:varchar_col;comment:可变长度字符串;"`
	TextCol               string          `json:"textCol" gorm:"column:text_col;comment:文本类型;"`
	TinyText              string          `json:"tinyText" gorm:"column:tiny_text;comment:短文本类型;"`
	MediumText            string          `json:"mediumText" gorm:"column:medium_text;comment:中等长度文本;"`
	LongText              string          `json:"longText" gorm:"column:long_text;comment:长文本类型;"`
	BinaryCol             []byte          `json:"binaryCol" gorm:"column:binary_col;comment:固定长度二进制数据;"`
	VarbinaryCol          []byte          `json:"varbinaryCol" gorm:"column:varbinary_col;comment:可变长度二进制数据;"`
	TinyBlobCol           []byte          `json:"tinyBlobCol" gorm:"column:tiny_blob_col;comment:小型BLOB;"`
	BlobCol               []byte          `json:"blobCol" gorm:"column:blob_col;comment:BLOB类型;"`
	MediumBlobCol         []byte          `json:"mediumBlobCol" gorm:"column:medium_blob_col;comment:中型BLOB;"`
	LongBlobCol           []byte          `json:"longBlobCol" gorm:"column:long_blob_col;comment:大型BLOB;"`
	DateCol               *time.Time      `json:"dateCol" gorm:"column:date_col;comment:日期值;"`
	TimeCol               typ.TimeType    `json:"timeCol" gorm:"column:time_col;comment:时间值;"`
	YearCol               *int16          `json:"yearCol" gorm:"column:year_col;comment:年份值;"`
	DatetimeCol           *time.Time      `json:"datetimeCol" gorm:"column:datetime_col;comment:日期时间;type:date"`
	TimestampCol          *time.Time      `json:"timestampCol" gorm:"column:timestamp_col;comment:时间戳;type:date"`
	JsonCol               json.RawMessage `json:"jsonCol" gorm:"column:json_col;comment:JSON格式数据类型;"`
	EnumCol               string          `json:"enumCol" gorm:"column:enum_col;comment:枚举类型;"`
	SetCol                string          `json:"setCol" gorm:"column:set_col;comment:集合类型;"`
	BitCol                bool            `json:"bitCol" gorm:"column:bit_col;comment:位字段类型;"`
	PointCol              []byte          `json:"pointCol" gorm:"column:point_col;comment:空间点类型;"`
	LinestringCol         []byte          `json:"linestringCol" gorm:"column:linestring_col;comment:线段类型;"`
	PolygonCol            []byte          `json:"polygonCol" gorm:"column:polygon_col;comment:多边形类型;"`
	MultipointCol         []byte          `json:"multipointCol" gorm:"column:multipoint_col;comment:多个点组成的集合;"`
	MultilinestringCol    []byte          `json:"multilinestringCol" gorm:"column:multilinestring_col;comment:多条线组成的集合;"`
	MultipolygonCol       []byte          `json:"multipolygonCol" gorm:"column:multipolygon_col;comment:多个多边形组成的集合;"`
	GeometryCol           []byte          `json:"geometryCol" gorm:"column:geometry_col;comment:通用几何类型;"`
	GeometrycollectionCol []byte          `json:"geometrycollectionCol" gorm:"column:geometrycollection_col;comment:几何对象集合类型;"`
}

// DataTypesDemo数据类型的示例表
func (DataTypesDemo) TableName() string {
	return "data_types_demo"
}
