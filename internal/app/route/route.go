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

	publicAPI := r.Group("/api")
	{
		publicAPI.POST("/sessions", userAPI.LoginHandler)
		publicAPI.GET("/cluster", cluster.Register)
		publicAPI.GET("/ws/share", wsAPI.WebsocketShareHandle)
		// Keep existing task trigger links usable.
		publicAPI.GET("/task/api-key/:key", taskAPI.RunTaskByKey)
	}

	apiGroup := r.Group("/api", authMiddleware.Auth)
	{
		wsGroup := apiGroup.Group("/ws")
		{
			wsGroup.GET("", wsAPI.WebsocketHandle)
			wsGroup.GET("/shares", wsAPI.GetWsShareList, middle.RolePermission(types.RoleAdmin))
			wsGroup.DELETE("/shares", wsAPI.DeleteWsShareByID, middle.RolePermission(types.RoleAdmin))
		}

		processGroup := apiGroup.Group("/processes")
		{
			processGroup.POST("/stop", procAPI.KillProcess)
			processGroup.GET("", procAPI.GetProcessList)
			processGroup.GET("/wait", procAPI.GetProcessList, ProcessWaitCond.WaitGetMiddel)
			processGroup.POST("/start", procAPI.StartProcess)
			processGroup.POST("/start-all", procAPI.StartAllProcess)
			processGroup.POST("/stop-all", procAPI.KillAllProcess)
			processGroup.POST("/shares", procAPI.ProcessCreateShare, middle.RolePermission(types.RoleAdmin))
			processGroup.POST("/control", procAPI.ProcessControl, middle.RolePermission(types.RoleAdmin), ProcessWaitCond.WaitTriggerMiddel)

			proConfigGroup := processGroup.Group("/configs")
			{
				proConfigGroup.POST("", procAPI.CreateProcess, middle.RolePermission(types.RoleRoot), ProcessWaitCond.WaitTriggerMiddel)
				proConfigGroup.DELETE("", procAPI.DeleteProcess, middle.RolePermission(types.RoleRoot), ProcessWaitCond.WaitTriggerMiddel)
				proConfigGroup.PUT("", procAPI.UpdateProcessConfig, middle.RolePermission(types.RoleRoot), ProcessWaitCond.WaitTriggerMiddel)
				proConfigGroup.GET("", procAPI.GetProcessConfig, middle.RolePermission(types.RoleAdmin))
			}
		}

		taskGroup := apiGroup.Group("/tasks")
		{
			taskGroup.GET("/:id", taskAPI.GetTaskByID, middle.RolePermission(types.RoleAdmin))
			taskGroup.GET("", taskAPI.GetTaskList, middle.RolePermission(types.RoleAdmin))
			taskGroup.GET("/wait", taskAPI.GetTaskList, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitGetMiddel)
			taskGroup.POST("", taskAPI.CreateTask, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitTriggerMiddel)
			taskGroup.DELETE("/:id", taskAPI.DeleteTaskByID, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitTriggerMiddel)
			taskGroup.PUT("", taskAPI.EditTask, middle.RolePermission(types.RoleAdmin), TaskWaitCond.WaitTriggerMiddel)
			taskGroup.POST("/:id/start", taskAPI.StartTask, middle.RolePermission(types.RoleAdmin))
			taskGroup.POST("/:id/stop", taskAPI.StopTask, middle.RolePermission(types.RoleAdmin))
			taskGroup.POST("/:id/api-key", taskAPI.CreateTaskAPIKey, middle.RolePermission(types.RoleAdmin))
		}

		userGroup := apiGroup.Group("/users")
		{
			userGroup.POST("", userAPI.CreateUser, middle.RolePermission(types.RoleRoot))
			userGroup.PUT("", userAPI.EditUser, middle.RolePermission(types.RoleUser))
			userGroup.DELETE("", userAPI.DeleteUser, middle.RolePermission(types.RoleRoot))
			userGroup.GET("", userAPI.GetUserList, middle.RolePermission(types.RoleRoot))
		}

		pushGroup := apiGroup.Group("/push-configs", middle.RolePermission(types.RoleAdmin))
		{
			pushGroup.GET("", pushAPI.GetPushList)
			pushGroup.GET("/:id", pushAPI.GetPushByID)
			pushGroup.POST("", pushAPI.AddPushConfig)
			pushGroup.PUT("", pushAPI.UpdatePushConfig)
			pushGroup.DELETE("/:id", pushAPI.DeletePushConfig)
		}

		eventGroup := apiGroup.Group("/events", middle.RolePermission(types.RoleAdmin))
		{
			eventGroup.GET("", eventAPI.GetEventList)
		}

		permissionGroup := apiGroup.Group("/permissions", middle.RolePermission(types.RoleRoot))
		{
			permissionGroup.GET("", permissionAPI.GetPermissionList)
			permissionGroup.PUT("", permissionAPI.EditPermssion, ProcessWaitCond.WaitTriggerMiddel)
		}

		logGroup := apiGroup.Group("/logs", middle.RolePermission(types.RoleUser))
		{
			logGroup.POST("/search", logAPI.GetLog)
			logGroup.GET("/running", logAPI.GetRunningLog)
		}

		configGroup := apiGroup.Group("/settings", middle.RolePermission(types.RoleRoot))
		{
			configGroup.GET("", configAPI.GetSystemConfiguration)
			configGroup.PUT("", configAPI.SetSystemConfiguration)
		}
		metricGroup := apiGroup.Group("/metrics", middle.RolePermission(types.RoleAdmin))
		{
			metricGroup.GET("/logs", metricAPI.GetLogicStatsticMetric)
			metricGroup.GET("/performance", metricAPI.GetPerformceUsage)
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
