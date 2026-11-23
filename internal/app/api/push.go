package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
)

type PushAPI struct {
	pushLogic *logic.PushLogic
}

func NewPushAPI(pushLogic *logic.PushLogic) *PushAPI {
	return &PushAPI{
		pushLogic: pushLogic,
	}
}

func (p *PushAPI) GetPushList(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, model.Response[[]*model.Push]{
		Data:    p.pushLogic.GetPushList(),
		Message: "success",
		Code:    0,
	})
}

func (p *PushAPI) GetPushByID(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, model.Response[*model.Push]{
		Data:    p.pushLogic.GetPushConfigByID(req.ID),
		Message: "success",
		Code:    0,
	})
}

func (p *PushAPI) AddPushConfig(ctx *echo.Context) error {
	var req model.Push
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return p.pushLogic.AddPushConfig(req)
}

func (p *PushAPI) UpdatePushConfig(ctx *echo.Context) error {
	var req model.Push
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return p.pushLogic.UpdatePushConfig(req)
}

func (p *PushAPI) DeletePushConfig(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return p.pushLogic.DeletePushConfig(req.ID)
}
