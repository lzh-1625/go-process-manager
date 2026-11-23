package route

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/pprof"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app/api"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/middle"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
	"github.com/lzh-1625/go_process_manager/log"
	"github.com/lzh-1625/go_process_manager/resources"
)

func NewRoute(
	wsAPI *api.WsAPI,
	procAPI *api.ProcAPI,
	taskAPI *api.TaskAPI,
	userAPI *api.UserAPI,
	pushAPI *api.PushAPI,
	eventAPI *api.EventAPI,
	cluster *api.ClusterAPI,
	permissionAPI *api.PermissionAPI,
	logAPI *api.LogAPI,
	configAPI *api.ConfigAPI,
	metricAPI *api.MetricAPI,
	loggerMiddleware *middle.EventLoggerMiddleware,
	authMiddleware *middle.AuthMiddleware,

) *echo.Echo {

	r := echo.New()
	r.Use(middleware.Recover())
	r.Use(middle.Logger)

	// close echo default log print
	r.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))

	r.HTTPErrorHandler = func(c *echo.Context, err error) {
		log.Logger.Warn(err)
		c.JSON(http.StatusInternalServerError, model.Response[struct{}]{
			Code:    -1,
			Message: "error: " + err.Error(),
		})
	}
	r.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if err := next(c); err != nil {
				return err
			}
			if resp, err := echo.UnwrapResponse(c.Response()); err == nil && !resp.Committed && !c.IsWebSocket() {
				return c.JSON(http.StatusOK, model.Response[any]{
					Code:    0,
					Message: "success",
				})
			}
			return nil
		}
	})
	if config.CF.StaticResourceCahce {
		r.Use(middle.CacheMiddleware())
	}
	if config.CF.GZipEnable {
		r.Use(middleware.Gzip())
	}
	// static file
	r.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		HTML5:      true,
		Root:       "dist",
		Index:      "index.html",
		Filesystem: resources.Templates,
		Browse:     true,
	}))
	if config.CF.PprofEnable {
		pprofInit(r)
	}

	if os.Getenv("GPM_DEMO") == "true" {
		r.Use(middle.DemoMiddle())
	}
	r.Use(loggerMiddleware.EventLogger)

	ProcessWaitCond := middle.NewWaitCond(logic.ProcessWaitCond())
	TaskWaitCond := middle.NewWaitCond(logic.TaskWaitCond())

	apiGroup := r.Group("/api")
	apiGroup.Use(authMiddleware.Auth)
	{
		wsGroup := apiGroup.Group("/ws")
		{
			wsGroup.GET("", wsAPI.WebsocketHandle)
			wsGroup.GET("/share", wsAPI.WebsocketShareHandle)
			wsGroup.GET("/token/list", wsAPI.GetWsShareList, middle.RolePermission(types.RoleAdmin))
			wsGroup.DELETE("/token", wsAPI.DeleteWsShareByID, middle.RolePermission(types.RoleAdmin))
		}

		apiGroup.Group("/cluster").GET("", cluster.Register)

		processGroup := apiGroup.Group("/process")
		{
			processGroup.DELETE("", procAPI.KillProcess)
			processGroup.GET("", procAPI.GetProcessList)
			processGroup.GET("/wait", procAPI.GetProcessList, ProcessWaitCond.WaitGetMiddel)
			processGroup.PUT("", procAPI.StartProcess)
			processGroup.PUT("/all", procAPI.StartAllProcess)
			processGroup.DELETE("/all", procAPI.KillAllProcess)
			processGroup.POST("/share", procAPI.ProcessCreateShare, middle.RolePermission(types.RoleAdmin))
			processGroup.GET("/control", procAPI.ProcessControl, middle.RolePermission(types.RoleAdmin), ProcessWaitCond.WaitTriggerMiddel)

			proConfigGroup := processGroup.Group("/config")
			{
				proConfigGroup.POST("", procAPI.CreateProcess, middle.RolePermission(types.RoleRoot), ProcessWaitCond.WaitTriggerMiddel)
				proConfigGroup.DELETE("", procAPI.DeleteProcess, middle.RolePermission(types.RoleRoot), ProcessWaitCond.WaitTriggerMiddel)
				proConfigGroup.PUT("", procAPI.UpdateProcessConfig, middle.RolePermission(types.RoleRoot))
				proConfigGroup.GET("", procAPI.GetProcessConfig, middle.RolePermission(types.RoleAdmin))
			}
		}

		taskGroup := apiGroup.Group("/task")
		{
			taskGroup.GET("", taskAPI.GetTaskByID, middle.RolePermission(types.RoleAdmin))
			taskGroup.GET("/all", taskAPI.GetTaskList, middle.RolePermission(types.RoleAdmin))
			taskGroup.GET("/all/wait", taskAPI.GetTaskList, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitGetMiddel)
			taskGroup.POST("", taskAPI.CreateTask, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitTriggerMiddel)
			taskGroup.DELETE("", taskAPI.DeleteTaskByID, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitTriggerMiddel)
			taskGroup.PUT("", taskAPI.EditTask, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitTriggerMiddel)
			taskGroup.GET("/start", taskAPI.StartTask, middle.RolePermission(types.RoleAdmin))
			taskGroup.GET("/stop", taskAPI.StopTask, middle.RolePermission(types.RoleAdmin))
			taskGroup.POST("/key", taskAPI.CreateTaskAPIKey, middle.RolePermission(types.RoleAdmin))
			taskGroup.GET("/api-key/:key", taskAPI.RunTaskByKey)
		}

		userGroup := apiGroup.Group("/user")
		{
			userGroup.POST("/login", userAPI.LoginHandler)
			userGroup.POST("", userAPI.CreateUser, middle.RolePermission(types.RoleRoot))
			userGroup.PUT("", userAPI.EditUser, middle.RolePermission(types.RoleUser))
			userGroup.DELETE("", userAPI.DeleteUser, middle.RolePermission(types.RoleRoot))
			userGroup.GET("", userAPI.GetUserList, middle.RolePermission(types.RoleRoot))
		}

		pushGroup := apiGroup.Group("/push", middle.RolePermission(types.RoleAdmin))
		{
			pushGroup.GET("/list", pushAPI.GetPushList)
			pushGroup.GET("", pushAPI.GetPushByID)
			pushGroup.POST("", pushAPI.AddPushConfig)
			pushGroup.PUT("", pushAPI.UpdatePushConfig)
			pushGroup.DELETE("", pushAPI.DeletePushConfig)
		}

		eventGroup := apiGroup.Group("/event", middle.RolePermission(types.RoleAdmin))
		{
			eventGroup.GET("", eventAPI.GetEventList)
		}

		permissionGroup := apiGroup.Group("/permission", middle.RolePermission(types.RoleRoot))
		{
			permissionGroup.GET("/list", permissionAPI.GetPermissionList)
			permissionGroup.PUT("", permissionAPI.EditPermssion, ProcessWaitCond.WaitTriggerMiddel)
		}

		logGroup := apiGroup.Group("/log", middle.RolePermission(types.RoleUser))
		{
			logGroup.POST("", logAPI.GetLog)
			logGroup.GET("/running", logAPI.GetRunningLog)
		}

		configGroup := apiGroup.Group("/config", middle.RolePermission(types.RoleRoot))
		{
			configGroup.GET("", configAPI.GetSystemConfiguration)
			configGroup.PUT("", configAPI.SetSystemConfiguration)
		}
		metricGroup := apiGroup.Group("/metric", middle.RolePermission(types.RoleAdmin))
		{
			metricGroup.GET("/log", metricAPI.GetLogicStatsticMetric)
			metricGroup.GET("/performce", metricAPI.GetPerformceUsage)
		}
	}
	return r
}

func pprofInit(r *echo.Echo) {
	g := r.Group("/debug/pprof")
	g.GET("/", echo.WrapHandler(http.HandlerFunc(pprof.Index)))
	g.GET("/cmdline", echo.WrapHandler(http.HandlerFunc(pprof.Cmdline)))
	g.GET("/profile", echo.WrapHandler(http.HandlerFunc(pprof.Profile)))
	g.GET("/symbol", echo.WrapHandler(http.HandlerFunc(pprof.Symbol)))
	g.GET("/trace", echo.WrapHandler(http.HandlerFunc(pprof.Trace)))
	g.GET("/heap", echo.WrapHandler(pprof.Handler("heap")))
	g.GET("/goroutine", echo.WrapHandler(pprof.Handler("goroutine")))
	g.GET("/threadcreate", echo.WrapHandler(pprof.Handler("threadcreate")))
	g.GET("/block", echo.WrapHandler(pprof.Handler("block")))
	log.Logger.Debug("enable pprof")
}
