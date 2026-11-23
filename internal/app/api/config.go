package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/repository/search"
)

type ConfigAPI struct {
	configLogic *logic.ConfigLogic
	ILogLogic   search.ILogLogic
}

func NewConfigAPI(configLogic *logic.ConfigLogic, ILogLogic search.ILogLogic) *ConfigAPI {
	return &ConfigAPI{
		configLogic: configLogic,
		ILogLogic:   ILogLogic,
	}
}

func (c *ConfigAPI) GetSystemConfiguration(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, model.Response[[]model.SystemConfigurationVo]{
		Data:    c.configLogic.GetSystemConfiguration(),
		Message: "success",
	})
}

func (c *ConfigAPI) SetSystemConfiguration(ctx *echo.Context) error {
	req := map[string]string{}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return c.configLogic.SetSystemConfiguration(req)
}
