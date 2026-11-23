package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/process"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
	"github.com/lzh-1625/go_process_manager/log"
	"github.com/lzh-1625/go_process_manager/utils"

	"github.com/gorilla/websocket"
)

type WsAPI struct {
	processCtlLogic *logic.ProcessCtlLogic
	wsShareLogic    *logic.WsShareLogic
	eventLogic      *logic.EventLogic
	permissionAPI   *PermissionAPI
	cluster         *logic.ClusterMaster
}

func NewWsAPI(
	processCtlLogic *logic.ProcessCtlLogic,
	wsShareLogic *logic.WsShareLogic,
	eventLogic *logic.EventLogic,
	permissionAPI *PermissionAPI,
	cluster *logic.ClusterMaster) *WsAPI {
	return &WsAPI{
		processCtlLogic: processCtlLogic,
		wsShareLogic:    wsShareLogic,
		eventLogic:      eventLogic,
		permissionAPI:   permissionAPI,
		cluster:         cluster,
	}
}

type WsConnetInstance struct {
	WsConnect  *websocket.Conn
	wsLock     sync.Mutex
	CancelFunc context.CancelFunc
	timer      *time.Timer
}

func (w *WsConnetInstance) Write(b []byte) (int, error) {
	w.wsLock.Lock()
	defer w.wsLock.Unlock()
	w.timer.Reset(time.Minute * time.Duration(config.CF.TerminalConnectTimeout))
	return 0, w.WsConnect.WriteMessage(websocket.BinaryMessage, b)
}

func (w *WsConnetInstance) Close() error {
	w.CancelFunc()
	return nil
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow requests from all origins.
	},
}

func (w *WsAPI) WebsocketHandle(ctx *echo.Context) (err error) {
	var req model.WebsocketHandleReq
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	if !w.permissionAPI.hasOprPermission(ctx, req.UUID, types.OperationTerminal, req.Node) {
		return errors.New("not permission")
	}
	if req.Node != "" {
		if !isAdmin(ctx) {
			return errors.New("administrator access is required to open a remote process terminal")
		}
		return w.clusterWs(ctx, req)
	}
	reqUser := getUserName(ctx)
	proc, err := w.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		return err
	}
	write := proc.Control.Controller == reqUser || proc.VerifyControl()
	conn, err := upgrader.Upgrade(ctx.Response(), ctx.Request(), nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	log.Logger.Infow("ws connection success", "user", reqUser, "process", proc.Name)

	wsCtx, cancel := context.WithCancel(ctx.Request().Context())
	defer cancel()

	timer := time.NewTimer(time.Minute * time.Duration(config.CF.TerminalConnectTimeout))
	defer timer.Stop()
	wci := &WsConnetInstance{
		WsConnect:  conn,
		CancelFunc: cancel,
		wsLock:     sync.Mutex{},
		timer:      timer,
	}
	if err := proc.ReadCache(wci); err != nil {
		return nil
	}
	if proc.State.State != types.ProcessStateRunning {
		return nil
	}
	write = write && w.permissionAPI.hasOprPermission(ctx, req.UUID, types.OperationTerminalWrite, req.Node)
	if write {
		proc.SetTerminalSize(req.Cols, req.Rows)
	}
	w.startWsConnect(wci, cancel, proc, write)
	name := fmt.Sprintf("%s:%d", reqUser, time.Now().UnixMicro())
	proc.AddWriter(name, wci)
	defer proc.DeleteWriter(name)
	conn.SetCloseHandler(func(_ int, _ string) error {
		cancel()
		return nil
	})
	select {
	case <-proc.StopChan:
		log.Logger.Infow("ws connection closed", "reason", "process stopped, force close ws connection")
	case <-timer.C:
		log.Logger.Infow("ws connection closed", "reason", "connection timeout")
	case <-wsCtx.Done():
		log.Logger.Infow("ws connection closed", "reason", "tcp connection closed")
	}
	return
}

func (w *WsAPI) WebsocketShareHandle(ctx *echo.Context) (err error) {
	var req model.WebsocketHandleReq
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	data, err := w.wsShareLogic.GetWsShareDataByToken(req.Token)
	if err != nil {
		return err
	}
	if data.ExpireTime.Before(time.Now()) {
		return errors.New("share expired")
	}
	proc, err := w.processCtlLogic.GetProcess(data.Pid)
	if err != nil {
		return err
	}
	guestName := fmt.Sprintf("guest-%d:%d", data.ID, time.Now().UnixMicro()) // construct guest username
	if proc.State.State != types.ProcessStateRunning {
		return errors.New("process not is running")
	}
	conn, err := upgrader.Upgrade(ctx.Response(), ctx.Request(), nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	log.Logger.Infow("ws connection success", "user", data.CreateBy, "process", proc.Name)
	data.LastLink = time.Now()
	w.wsShareLogic.Edit(data)
	wsCtx, cancel := context.WithCancel(ctx.Request().Context())
	defer cancel()

	timer := time.NewTimer(time.Minute * time.Duration(config.CF.TerminalConnectTimeout))
	defer timer.Stop()

	wci := &WsConnetInstance{
		WsConnect:  conn,
		CancelFunc: cancel,
		wsLock:     sync.Mutex{},
		timer:      timer,
	}
	if err := proc.ReadCache(wci); err != nil {
		return nil
	}
	write := data.Write && proc.VerifyControl()
	if write {
		proc.SetTerminalSize(req.Cols, req.Rows)
	}
	w.startWsConnect(wci, cancel, proc, write)
	proc.AddWriter(guestName, wci)
	defer proc.DeleteWriter(guestName)
	conn.SetCloseHandler(func(_ int, _ string) error {
		cancel()
		return nil
	})
	select {
	case <-proc.StopChan:
		log.Logger.Infow("ws connection closed", "reason", "process stopped, force close ws connection")
	case <-timer.C:
		log.Logger.Infow("ws connection closed", "reason", "connection timeout")
	case <-wsCtx.Done():
		log.Logger.Infow("ws connection closed", "reason", "tcp connection closed")
	case <-time.After(time.Until(data.ExpireTime)):
		log.Logger.Infow("ws connection closed", "reason", "share time expired")
	}
	return
}

func (w *WsAPI) startWsConnect(wci *WsConnetInstance, cancel context.CancelFunc, proc *process.Process, write bool) {
	log.Logger.Debugw("ws read thread started")
	go func() {
		for {
			_, b, err := wci.WsConnect.ReadMessage()
			if err != nil {
				log.Logger.Debugw("ws read thread exited", "info", err)
				cancel()
				return
			}
			if write {
				proc.WriteBytes(b)
			}
		}
	}()

	// proactive health check
	pongChan := make(chan struct{})
	wci.WsConnect.SetPongHandler(func(appData string) error {
		pongChan <- struct{}{}
		return nil
	})
	timer := time.NewTicker(time.Second)
	go func() {
		defer timer.Stop()
		for {
			wci.wsLock.Lock()
			wci.WsConnect.WriteMessage(websocket.PingMessage, nil)
			wci.wsLock.Unlock()
			select {
			case <-timer.C:
				cancel()
				return
			case <-pongChan:
			}
			time.Sleep(time.Second * time.Duration(config.CF.WsHealthCheckInterval))
			timer.Reset(time.Second)
		}
	}()

}

func (w *WsAPI) GetWsShareList(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, model.Response[[]*model.WsShare]{
		Data:    w.wsShareLogic.GetWsShareList(),
		Message: "success",
		Code:    0,
	})
}

func (w *WsAPI) DeleteWsShareByID(ctx *echo.Context) error {
	var req struct {
		ID int `query:"id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return w.wsShareLogic.DeleteByID(req.ID)
}

func (w *WsAPI) clusterWs(ctx *echo.Context, req model.WebsocketHandleReq) error {
	conn, err := upgrader.Upgrade(ctx.Response(), ctx.Request(), nil)
	if err != nil {
		return err
	}
	var node *logic.Node
	if err := w.cluster.Do(req.Node, func(n *logic.Node) error {
		node = n
		return nil
	}); err != nil {
		return err
	}
	ch := make(chan []byte, 64)
	defer close(ch)
	go func() {
		for b := range ch {
			conn.WriteMessage(websocket.BinaryMessage, b)
		}
	}()
	session := uuid.NewString()
	cancel := node.AddHandler(logic.ClusterMsgHandler{
		Pass: func(cm model.ClusterMessage) bool { return cm.Session == session },
		Handle: func(cm model.ClusterMessage) {
			select {
			case ch <- cm.Data:
			default:
				log.Logger.Warnw("dropped remote terminal data because the buffer is full", "node", req.Node, "uuid", req.UUID)
			}
		},
	})
	defer cancel()
	user := fmt.Sprintf("[%s]:%d", getUserName(ctx), time.Now().UnixMilli())
	node.WriteJSON(model.ClusterMessage{
		Session: session,
		Type:    types.ClusterMessageProcessTerminalConnect,
		Data: utils.UnwarpIgnore(json.Marshal(model.ClusterTerminalRequest{
			User: user,
			UUID: req.UUID,
			Cols: req.Cols,
			Rows: req.Rows,
		})),
	})

	defer conn.Close()
	defer node.TerminalDisconnect(req.UUID, user)
	for {
		_, b, err := conn.ReadMessage()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		node.WriteJSON(model.ClusterMessage{
			Type: types.ClusterMessageProcessTerminalData,
			Data: utils.UnwarpIgnore(json.Marshal(model.ClusterTerminalRequest{
				UUID: req.UUID,
				Data: b,
			})),
		})
	}

}
