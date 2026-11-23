package api

import (
	"errors"
	"net/http"
	"slices"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/repository/search"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
)

type LogAPI struct {
	permissionLogic *logic.PermissionLogic
	ILogLogic       search.ILogLogic
	logHandler      *logic.LogHandler
}

func NewLogAPI(permissionLogic *logic.PermissionLogic, ILogLogic search.ILogLogic) *LogAPI {
	return &LogAPI{
		permissionLogic: permissionLogic,
		ILogLogic:       ILogLogic,
	}
}

func (a *LogAPI) GetLog(ctx *echo.Context) error {
	var req model.GetLogReq
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	if !isAdmin(ctx) {
		processNameList := a.permissionLogic.GetProcessNameByPermission(getUserName(ctx), types.OperationLog)

		if len(req.FilterName) == 0 {
			req.FilterName = processNameList
		} else {
			req.FilterName = slices.DeleteFunc(req.FilterName, func(s string) bool {
				return !slices.Contains(processNameList, s)
			})
		}

		if len(req.FilterName) == 0 {
			return errors.New("no information found")
		}
	}
	data, err := a.ILogLogic.Search(req)
	if err != nil {
		return ctx.JSON(http.StatusOK, model.Response[any]{
			Message: err.Error(),
			Code:    -1,
		})
	}
	return ctx.JSON(http.StatusOK, model.Response[*model.LogResp]{
		Data:    data,
		Message: "success",
		Code:    0,
	})
}

func (a *LogAPI) GetRunningLog(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, a.logHandler.GetRunning())
}
