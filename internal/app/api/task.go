package api

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
)

type TaskAPI struct {
	taskLogic *logic.TaskLogic
}

func NewTaskAPI(taskLogic *logic.TaskLogic) *TaskAPI {
	return &TaskAPI{
		taskLogic: taskLogic,
	}
}

func (t *TaskAPI) CreateTask(ctx *echo.Context) error {
	var req model.Task
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return t.taskLogic.CreateTask(req)
}

func (t *TaskAPI) GetTaskByID(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	result, err := t.taskLogic.GetTaskByID(req.ID)
	if err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, model.Response[*model.Task]{
		Data:    result,
		Message: "success",
		Code:    0,
	})
}

func (t *TaskAPI) GetTaskList(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, model.Response[[]model.TaskVo]{
		Data:    t.taskLogic.GetAllTaskJob(),
		Message: "success",
		Code:    0,
	})
}

func (t *TaskAPI) DeleteTaskByID(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return t.taskLogic.DeleteTask(req.ID)
}

func (t *TaskAPI) StartTask(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	go t.taskLogic.RunTaskByID(
		context.WithValue(context.Background(), types.CtxTaskUser{}, getUserName(ctx)), req.ID,
	)
	return nil
}

func (t *TaskAPI) StopTask(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return t.taskLogic.StopTaskJob(req.ID)
}

func (t *TaskAPI) EditTask(ctx *echo.Context) error {
	var req model.Task
	if err := ctx.Bind(&req); err != nil {
		return err
	}

	return t.taskLogic.EditTask(&req)
}

func (t *TaskAPI) RunTaskByKey(ctx *echo.Context) error {
	return t.taskLogic.RunTaskByKey(context.TODO(), ctx.Param("key"))
}

func (t *TaskAPI) CreateTaskAPIKey(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return t.taskLogic.CreateAPIKey(req.ID)
}
