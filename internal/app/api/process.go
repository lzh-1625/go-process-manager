package api

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/process"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
	"github.com/lzh-1625/go_process_manager/utils"
)

type ProcAPI struct {
	processCtlLogic *logic.ProcessCtlLogic
	wsShareLogic    *logic.WsShareLogic
	permissionAPI   *PermissionAPI
	clusterMaster   *logic.ClusterMaster
}

func NewProcAPI(
	processCtlLogic *logic.ProcessCtlLogic,
	wsShareLogic *logic.WsShareLogic,
	permissionAPI *PermissionAPI,
	clusterMaster *logic.ClusterMaster) *ProcAPI {
	return &ProcAPI{
		processCtlLogic: processCtlLogic,
		wsShareLogic:    wsShareLogic,
		permissionAPI:   permissionAPI,
		clusterMaster:   clusterMaster,
	}
}

func (p *ProcAPI) CreateProcess(ctx *echo.Context) error {
	var req model.Process
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	proc, err := p.processCtlLogic.CreateProcess(req)
	if err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, model.Response[map[string]any]{
		Data: map[string]any{
			"uuid": proc.UUID,
		},
		Message: "success",
		Code:    0,
	})
}

func (p *ProcAPI) DeleteProcess(ctx *echo.Context) error {
	var req struct {
		UUID int `query:"uuid"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	if err := p.processCtlLogic.DeleteProcess(req.UUID); err != nil {
		return err
	}
	return nil
}

func (p *ProcAPI) KillProcess(ctx *echo.Context) error {
	var req struct {
		UUID    int    `query:"uuid"`
		SIGKILL bool   `query:"sigkill"`
		Node    string `query:"node"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	if !p.permissionAPI.hasOprPermission(ctx, req.UUID, types.OperationStop, req.Node) {
		return errors.New("not permission")
	}
	if req.Node != "" {
		return p.clusterMaster.Do(req.Node, func(n *logic.Node) error {
			if req.SIGKILL {
				return n.Kill9(req.UUID)
			}
			return n.Kill(req.UUID)
		})
	}
	proc, err := p.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		return err
	}
	proc.ResetRestartTimes()
	return proc.Operate(getUserName(ctx), func() error {
		if req.SIGKILL {
			return proc.Kill9()
		}
		return proc.Kill()
	})
}

func (p *ProcAPI) StartProcess(ctx *echo.Context) error {
	var req struct {
		UUID int    `json:"uuid"`
		Node string `query:"node"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	if !p.permissionAPI.hasOprPermission(ctx, req.UUID, types.OperationStart, req.Node) {
		return errors.New("not permission")
	}
	if req.Node != "" {
		return p.clusterMaster.Do(req.Node, func(n *logic.Node) error {
			return n.Start(req.UUID)
		})
	}
	proc, err := p.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		return err
	}
	if proc.State.State == types.ProcessStateStarting || proc.State.State == types.ProcessStateRunning {
		return errors.New("process is currently running")
	}
	proc.ResetRestartTimes() // Reset the current restart count when the process is started manually.
	return proc.Operate(getUserName(ctx), func() error {
		return proc.Start()
	})
}

func (p *ProcAPI) StartAllProcess(ctx *echo.Context) error {
	user := getUserName(ctx)
	if isAdmin(ctx) {
		p.processCtlLogic.ForEach(func(proc *process.Process) {
			proc.ResetRestartTimes()
			proc.Operate(user, func() error {
				return proc.Start()
			})
		})
	} else {
		p.processCtlLogic.ForEachByOwner(user, func(proc *process.Process) {
			proc.ResetRestartTimes()
			proc.Operate(user, func() error {
				return proc.Start()
			})
		})
	}
	return nil
}

func (p *ProcAPI) KillAllProcess(ctx *echo.Context) error {
	user := getUserName(ctx)
	wg := sync.WaitGroup{}
	if isAdmin(ctx) {
		p.processCtlLogic.ForEach(func(proc *process.Process) {
			wg.Go(func() {
				proc.ResetRestartTimes()
				proc.Operate(user, func() error {
					return proc.Kill()
				})
			})
		})
	} else {
		p.processCtlLogic.ForEachByOwner(user, func(proc *process.Process) {
			wg.Go(func() {
				proc.ResetRestartTimes()
				proc.Operate(user, func() error {
					return proc.Kill()
				})
			})
		})
	}
	wg.Wait()
	return nil
}

func (p *ProcAPI) GetProcessList(ctx *echo.Context) error {
	if isAdmin(ctx) {
		return ctx.JSON(http.StatusOK, model.Response[[]model.ProcessInfo]{
			Data:    append(p.processCtlLogic.GetProcessList(), p.clusterMaster.GetProcessList()...),
			Message: "success",
			Code:    0,
		})
	} else {
		return ctx.JSON(http.StatusOK, model.Response[[]model.ProcessInfo]{
			Data:    p.processCtlLogic.GetProcessListByUser(getUserName(ctx)),
			Message: "success",
			Code:    0,
		})
	}
}

func (p *ProcAPI) UpdateProcessConfig(ctx *echo.Context) error {
	var req model.Process
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	if req.Node != "" {
		return p.clusterMaster.Do(req.Node, func(n *logic.Node) error {
			return n.SetProcessConfig(req)
		})
	}
	return p.processCtlLogic.UpdateProcessConfig(req)
}

func (p *ProcAPI) GetProcessConfig(ctx *echo.Context) error {
	var req struct {
		UUID int    `query:"uuid"`
		Name string `query:"name"`
		Node string `query:"node"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}

	var data *model.Process
	if req.Node != "" {
		p.clusterMaster.Do(req.Node, func(n *logic.Node) (err error) {
			data, err = n.GetProcessConfig(req.UUID)
			return
		})
	} else {
		if req.UUID != 0 {
			pc, err := p.processCtlLogic.GetProcessConfigByID(req.UUID)
			if err != nil {
				return err
			}
			data = pc
		} else {
			pc, err := p.processCtlLogic.GetProcessConfigByName(req.Name)
			if err != nil {
				return err
			}
			data = pc
		}

	}

	return ctx.JSON(http.StatusOK, model.Response[*model.Process]{
		Data:    data,
		Message: "success",
		Code:    0,
	})
}

func (p *ProcAPI) ProcessControl(ctx *echo.Context) error {
	var req struct {
		UUID int `query:"uuid"`
		Time int `query:"time"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	user := getUserName(ctx)
	proc, err := p.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		return err
	}
	proc.ProcessControl(user, time.Second*time.Duration(req.Time))
	return nil
}

func (p *ProcAPI) ProcessCreateShare(ctx *echo.Context) error {
	var req model.ProcessShare
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	token := utils.UnwarpIgnore(uuid.NewRandom()).String()
	if err := p.wsShareLogic.AddShareData(model.WsShare{
		ExpireTime: time.Now().Add(time.Minute * time.Duration(req.Minutes)),
		Write:      req.Write,
		Token:      token,
		Pid:        req.Pid,
		CreateBy:   getUserName(ctx),
	}); err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, model.Response[any]{
		Data: struct {
			Token string `json:"token"`
		}{token},
		Message: "success",
		Code:    0,
	})
}
