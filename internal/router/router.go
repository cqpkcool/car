package router

import (
	"github.com/gin-gonic/gin"
	middleware "mbs/internal/middleware"
	carEcuController "mbs/internal/module/car/car_ecu/controller"
	carInfoController "mbs/internal/module/car/car_info/controller"
	carLogfileController "mbs/internal/module/car/car_logfile/controller"
	dmcuiqaInfoController "mbs/internal/module/car/dmcuiqa_info/controller"
	dtcController "mbs/internal/module/car/dtc/controller"
	eObdController "mbs/internal/module/car/e_obd/controller"
	ecuconfigController "mbs/internal/module/car/ecuconfig/controller"
	flashInfoController "mbs/internal/module/car/flash_info/controller"
	resultConfigInfo2Controller "mbs/internal/module/car/result_config_info2/controller"
	resultEolInfoController "mbs/internal/module/car/result_eol_info/controller"
	resultFlashInfoController "mbs/internal/module/car/result_flash_info/controller"
	resultIqaInfoController "mbs/internal/module/car/result_iqa_info/controller"
	softwarefileverController "mbs/internal/module/car/softwarefilever/controller"
	streamController "mbs/internal/module/car/stream/controller"
	vehicletypeController "mbs/internal/module/car/vehicletype/controller"
	fileController "mbs/internal/module/mbs/file/controller"
	mbsProgramController "mbs/internal/module/mbs/mbs_program/controller"
	menuController "mbs/internal/module/system/menu/controller"
	roleController "mbs/internal/module/system/role/controller"
	sysDatasourceController "mbs/internal/module/system/sys_datasource/controller"
	paramController "mbs/internal/module/system/sys_param/controller"
	tenantController "mbs/internal/module/system/tenant/controller"
	userController "mbs/internal/module/system/user/controller"
	dataTypesDemoController "mbs/internal/module/test/data_types_demo/controller"
)

// InitRouter 初始化路由
func InitRouter(r *gin.Engine) *gin.Engine {
	// 添加全局中间件
	r.Use(middleware.Cors())     // 跨域中间件
	r.Use(middleware.Logger())   // 日志中间件
	r.Use(middleware.Recovery()) // 恢复中间件

	// 静态文件服务
	r.Static("/static", "./static")

	// 设置模板函数
	//r.SetFuncMap(templateUtils.FuncMap())
	r.LoadHTMLGlob("templates/**/**/*")

	// 初始化API路由
	InitAPIRoutes(r)
	return r
}

// InitAPIRoutes 初始化API路由分组
func InitAPIRoutes(r *gin.Engine) {
	// 注册认证控制器 authController
	middleware.NewAuthController(r.Group(""))
	initSystemRoutes(r)
}

// initSystemRoutes 初始化系统模块路由
func initSystemRoutes(r *gin.Engine) {
	// 系统模块路由组
	systemGroup := r.Group("/api/system", middleware.Auth())
	viewSystem := r.Group("/view/system", middleware.ViewAuth())
	{
		// 各个模块的控制器会在创建时自动注册路由
		userController.NewUserController(viewSystem, systemGroup)
		roleController.NewRoleController(viewSystem, systemGroup)
		menuController.NewMenuController(viewSystem, systemGroup)
		tenantController.NewTenantController(viewSystem, systemGroup)
		fileController.NewFileController(viewSystem, systemGroup)
		paramController.NewSysParamController(viewSystem, systemGroup)
	}

	systemGroupNew := r.Group("/api/system", middleware.Auth())
	viewSystemNew := r.Group("/view/system", middleware.ViewAuth())
	{
		sysDatasourceController.NewSysDatasourceController(viewSystemNew, systemGroupNew)
	}

	carGroup := r.Group("/api/car", middleware.Auth())
	viewCar := r.Group("/view/car", middleware.ViewAuth())
	{
		carInfoController.NewCarInfoController(viewCar, carGroup)
		carEcuController.NewCarEcuController(viewCar, carGroup)
		flashInfoController.NewFlashInfoController(viewCar, carGroup)
		softwarefileverController.NewSoftwarefileverController(viewCar, carGroup)
		vehicletypeController.NewVehicletypeController(viewCar, carGroup)
		carLogfileController.NewCarLogfileController(viewCar, carGroup)
		dmcuiqaInfoController.NewDmcuiqaInfoController(viewCar, carGroup)
		dtcController.NewDtcController(viewCar, carGroup)
		eObdController.NewEObdController(viewCar, carGroup)
		ecuconfigController.NewEcuconfigController(viewCar, carGroup)
		resultConfigInfo2Controller.NewResultConfigInfo2Controller(viewCar, carGroup)
		resultEolInfoController.NewResultEolInfoController(viewCar, carGroup)
		resultFlashInfoController.NewResultFlashInfoController(viewCar, carGroup)
		resultIqaInfoController.NewResultIqaInfoController(viewCar, carGroup)
		streamController.NewStreamController(viewCar, carGroup)
	}

	mbsGroup := r.Group("/api/mbs", middleware.Auth())
	viewMbs := r.Group("/view/mbs", middleware.ViewAuth())
	{
		mbsProgramController.NewMbsProgramController(viewMbs, mbsGroup)
	}

	testGroup := r.Group("/api/test", middleware.Auth())
	viewTest := r.Group("/view/test", middleware.ViewAuth())
	{
		dataTypesDemoController.NewDataTypesDemoController(viewTest, testGroup)
	}

}
