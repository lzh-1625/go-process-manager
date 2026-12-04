package api

import (
	"errors"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
)

func NewClusterAPI(cluster *logic.ClusterMaster, processCtlLogic *logic.ProcessCtlLogic, eventLogic *logic.EventLogic) *ClusterAPI {
	return &ClusterAPI{cluster, processCtlLogic, eventLogic}
}

type ClusterAPI struct {
	cluster         *logic.ClusterMaster
	processCtlLogic *logic.ProcessCtlLogic
	eventLogic      *logic.EventLogic
}

func (c ClusterAPI) Register(ctx *echo.Context) (err error) {
	var req model.ClusterRegisterReq
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	if req.Token != config.CF.ClusterToken {
		return errors.New("invalid cluster registration token")
	}
	if req.Name == "" {
		return errors.New("cluster node name is required")
	}
	conn, err := upgrader.Upgrade(ctx.Response(), ctx.Request(), nil)
	if err != nil {
		return err
	}
	n, err := c.cluster.AddNode(req.Name, conn)
	if err != nil {
		return err
	}
	c.eventLogic.Create(req.Name, "", types.EventClusterConnect, "role", "master", "ip", ctx.RealIP())
	defer c.cluster.DelNode(req.Name)
	<-n.Ctx.Done()
	return nil
}
