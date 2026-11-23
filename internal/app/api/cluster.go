package api

import (
	"errors"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
)

func NewClusterAPI(cluster *logic.ClusterMaster, processCtlLogic *logic.ProcessCtlLogic) *ClusterAPI {
	return &ClusterAPI{cluster, processCtlLogic}
}

type ClusterAPI struct {
	cluster         *logic.ClusterMaster
	processCtlLogic *logic.ProcessCtlLogic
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
	defer c.cluster.DelNode(req.Name)
	<-n.Ctx.Done()
	return nil
}
