package logic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
	"github.com/lzh-1625/go_process_manager/log"
	"github.com/lzh-1625/go_process_manager/utils"
)

func NewClusterMaster() *ClusterMaster {
	return &ClusterMaster{Nodes: map[string]*Node{}}
}

type ClusterMaster struct {
	Nodes map[string]*Node
	Lock  sync.RWMutex
}

func (c *ClusterMaster) Do(name string, fn func(*Node) error) error {
	c.Lock.RLock()
	node, ok := c.Nodes[name]
	if !ok {
		c.Lock.RUnlock()
		return errors.New("cluster node is not registered")
	}
	c.Lock.RUnlock()
	return fn(node)
}

func (c *ClusterMaster) ForEach(f func(string, *Node)) {
	c.Lock.RLock()
	defer c.Lock.RUnlock()
	for k, v := range c.Nodes {
		f(k, v)
	}
}

func (c *ClusterMaster) GetProcessList() []model.ProcessInfo {
	result := []model.ProcessInfo{}
	c.ForEach(func(name string, n *Node) {
		result = append(result, n.GetProcessList()...)
	})
	return result
}

func (c *ClusterMaster) AddNode(name string, conn *websocket.Conn) (*Node, error) {
	c.Lock.RLock()
	if _, ok := c.Nodes[name]; ok {
		c.Lock.RUnlock()
		return nil, errors.New("a cluster node with this name is already registered")
	}

	c.Lock.RUnlock()
	c.Lock.Lock()
	defer c.Lock.Unlock()

	if _, ok := c.Nodes[name]; ok {
		return nil, errors.New("a cluster node with this name is already registered")
	}
	log.Logger.Infow("cluster node registered", "node", name)
	node := NewNode(name, conn)
	c.Nodes[name] = node
	return node, nil
}

func (c *ClusterMaster) DelNode(name string) {
	c.Lock.Lock()
	defer c.Lock.Unlock()
	delete(c.Nodes, name)
}

type ClusterMsgHandler struct {
	Pass   func(model.ClusterMessage) bool
	Handle func(model.ClusterMessage)
}

func NewNode(name string, c *websocket.Conn) *Node {
	ctx, cancel := context.WithCancel(context.Background())
	node := &Node{C: c, Name: name, mh: map[string]ClusterMsgHandler{}, Ctx: ctx, cancel: cancel}
	go node.rec()
	node.AddHandler(ClusterMsgHandler{
		Pass: func(cm model.ClusterMessage) bool { return cm.Type == types.ClusterMessageProcessListPush },
		Handle: func(cm model.ClusterMessage) {
			log.Logger.Infow("received process list from cluster node", "node", name)
			var processes []model.ProcessInfo
			err := json.Unmarshal(cm.Data, &processes)
			if err != nil {
				log.Logger.Warnw("failed to decode process list from cluster node", "node", name, "err", err)
				return
			}
			for i := range processes {
				processes[i].Node = name
			}
			node.process.Store(&processes)
			ProcessWaitCond().Trigger()
		},
	})
	return node
}

type Node struct {
	C        *websocket.Conn
	connLock sync.Mutex
	Name     string
	mh       map[string]ClusterMsgHandler
	mhLock   sync.RWMutex
	Ctx      context.Context
	cancel   context.CancelFunc
	process  atomic.Pointer[[]model.ProcessInfo]
}

func (n *Node) AddHandler(handler ClusterMsgHandler) (cancel func()) {
	uuid := uuid.NewString()
	n.mhLock.Lock()
	n.mh[uuid] = handler
	n.mhLock.Unlock()

	return func() {
		n.mhLock.Lock()
		delete(n.mh, uuid)
		n.mhLock.Unlock()
	}
}

func (n *Node) GetProcessList() []model.ProcessInfo {
	data := n.process.Load()
	if data == nil {
		return nil
	}
	return *data
}

func (n *Node) TerminalDisconnect(uuid int, user string) error {
	_, err := n.request[model.ClusterTerminalRequest, struct{}](types.ClusterMessageProcessTerminalDisconnect, model.ClusterTerminalRequest{
		UUID: uuid,
		User: user,
	})
	return err
}

func (n *Node) Start(uuid int) error {
	_, err := n.request[model.ClusterProcessOperation, struct{}](types.ClusterMessageProcessOperation, model.ClusterProcessOperation{
		UUID:      uuid,
		Operation: "start",
	})
	return err
}

func (n *Node) Kill(uuid int) error {
	_, err := n.request[model.ClusterProcessOperation, struct{}](types.ClusterMessageProcessOperation, model.ClusterProcessOperation{
		UUID:      uuid,
		Operation: "kill",
	})
	return err
}

func (n *Node) Kill9(uuid int) error {
	_, err := n.request[model.ClusterProcessOperation, struct{}](types.ClusterMessageProcessOperation, model.ClusterProcessOperation{
		UUID:      uuid,
		Operation: "kill9",
	})
	return err
}

func (n *Node) GetProcessConfig(uuid int) (*model.Process, error) {
	return n.request[model.ClusterProcessOperation, *model.Process](types.ClusterMessageProcessGetConfig, model.ClusterProcessOperation{
		UUID: uuid,
	})
}

func (n *Node) SetProcessConfig(config model.Process) error {
	_, err := n.request[model.Process, struct{}](types.ClusterMessageProcessSetConfig, config)
	return err
}

func (n *Node) WriteJSON(data any) error {
	n.connLock.Lock()
	defer n.connLock.Unlock()
	if n.C == nil || n.C.WriteJSON(data) != nil {
		return errors.New("failed to send message to cluster node")
	}
	return nil
}

func (n *Node) request[T, U any](_type types.ClusterMessageType, req T) (U, error) {
	session := uuid.NewString()
	ch := make(chan model.ClusterMessage, 1)

	cancel := n.AddHandler(ClusterMsgHandler{
		Pass: func(cm model.ClusterMessage) bool {
			return cm.Session == session
		},
		Handle: func(cm model.ClusterMessage) {
			ch <- cm
		},
	})
	defer cancel()
	var result U
	b, err := json.Marshal(req)
	if err != nil {
		return result, err
	}
	if err := n.WriteJSON(model.ClusterMessage{
		Session: session,
		Type:    _type,
		Data:    b,
	}); err != nil {
		return result, err
	}
	select {
	case <-time.After(time.Second * time.Duration(config.CF.KillWaitTime+3)):
		return result, errors.New("timed out waiting for a response from the cluster node")
	case msg := <-ch:
		if msg.Type == types.ClusterMessageFailed {
			return result, errors.New("cluster node failed to handle the request")
		}
		if msg.Data == nil {
			return result, nil
		}
		if err := json.Unmarshal(msg.Data, &result); err != nil {
			return result, err
		}
		return result, nil
	}
}

func (n *Node) rec() {
	log.Logger.Infow("started listening for cluster node messages", "node", n.Name)
	defer log.Logger.Infow("stopped listening for cluster node messages", "node", n.Name)
	defer n.cancel()
	for {
		var msg model.ClusterMessage
		err := n.C.ReadJSON(&msg)
		if err != nil {
			if errors.Is(err, io.EOF) {
				log.Logger.Errorw("failed to read WebSocket message from cluster node", "node", n.Name, "err", err)
			}
			return
		}
		n.mhLock.RLock()
		for _, h := range n.mh {
			if h.Pass(msg) {
				h.Handle(msg)
			}
		}
		n.mhLock.RUnlock()
	}
}

func NewClusterClient(processCtlLogic *ProcessCtlLogic, eventLogic *EventLogic) *ClusterClient {
	return &ClusterClient{processCtlLogic, eventLogic, map[string]int{}, sync.Mutex{}}
}

type ClusterClient struct {
	processCtlLogic *ProcessCtlLogic
	eventLogic      *EventLogic
	remoteWriter    map[string]int
	rwl             sync.Mutex
}

func (c *ClusterClient) RegisterWithRetry(ctx context.Context, url string) {
	retries := 0
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		time.Sleep(time.Duration(min(retries*retries, 60)) * time.Second)
		retries++
		c.Register(url)
	}
}

func (c *ClusterClient) Register(url string) {
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Logger.Errorw("failed to connect to the cluster master", "err", err)
		return
	}
	log.Logger.Infow("connected to the cluster master")
	c.eventLogic.Create(config.CF.ClusterName, "", types.EventClusterConnect, "role", "node")
	defer func() {
		c.rwl.Lock()
		defer c.rwl.Unlock()
		for k, v := range c.remoteWriter {
			p, err := c.processCtlLogic.GetProcess(v)
			if err != nil {
				continue
			}
			p.DeleteWriter(k)
		}
	}()
	lock := sync.Mutex{}
	writeJSON := func(data any) error {
		lock.Lock()
		defer lock.Unlock()
		if err := conn.WriteJSON(data); err != nil {
			log.Logger.Warnw("failed to send WebSocket message to cluster master", "err", err)
			return err
		}
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go c.pushProcessList(ctx, writeJSON)
	for {
		var msg model.ClusterMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			return
		}
		reply := func(data []byte, err error) {
			var msgType types.ClusterMessageType
			if err != nil {
				log.Logger.Warnw("failed to handle cluster message", "type", msg.Type, "err", err)
				msgType = types.ClusterMessageFailed
			} else {
				msgType = types.ClusterMessageSuccess
			}
			if msg.Session != "" {
				writeJSON(model.ClusterMessage{Type: msgType, Session: msg.Session, Data: data})
			}
		}
		switch msg.Type {
		case types.ClusterMessageProcessOperation:
			go func() {
				reply(nil, c.processOperation(msg.Data))
			}()
		case types.ClusterMessageProcessGetConfig:
			reply(c.getProcessConfig(msg.Data))
		case types.ClusterMessageProcessSetConfig:
			reply(nil, c.setProcessConfig(msg.Data))
		case types.ClusterMessageProcessTerminalConnect:
			reply(nil, c.processTerminalConnect(msg, writeJSON))
		case types.ClusterMessageProcessTerminalDisconnect:
			reply(nil, c.processTerminalDisconnect(msg))
		case types.ClusterMessageProcessTerminalData:
			reply(nil, c.processTerminalData(msg))
		}
	}
}

func (c *ClusterClient) processOperation(b json.RawMessage) error {
	var req model.ClusterProcessOperation
	if err := json.Unmarshal(b, &req); err != nil {
		return err
	}
	p, err := c.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		log.Logger.Warnw("failed to look up process for process operation", "uuid", req.UUID, "err", err)
		return err
	}
	switch req.Operation {
	case "start":
		return p.Start()
	case "kill":
		return p.Kill()
	case "kill9":
		return p.Kill9()
	}
	return errors.New("unsupported cluster process operation")
}
func (c *ClusterClient) getProcessConfig(b json.RawMessage) ([]byte, error) {
	var req model.ClusterProcessOperation
	if err := json.Unmarshal(b, &req); err != nil {
		return nil, err
	}
	p, err := c.processCtlLogic.GetProcessConfigByID(req.UUID)
	if err != nil {
		return nil, err
	}
	return json.Marshal(p)
}

func (c *ClusterClient) setProcessConfig(b json.RawMessage) error {
	var config model.Process
	if err := json.Unmarshal(b, &config); err != nil {
		return err
	}
	return c.processCtlLogic.UpdateProcessConfig(config)
}

func (c *ClusterClient) processTerminalConnect(msg model.ClusterMessage, write func(data any) error) error {
	var req model.ClusterTerminalRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return err
	}
	p, err := c.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		log.Logger.Warnw("failed to look up process for terminal connection", "uuid", req.UUID, "err", err)
		return err
	}

	p.SetTerminalSize(req.Cols, req.Rows)
	writer := &TerminalImpl{write: write, session: msg.Session}
	if err := p.ReadCache(writer); err != nil {
		return err
	}
	if p.State.State != types.ProcessStateRunning {
		return errors.New("cannot connect terminal because the process is not running")
	}
	p.AddWriter(req.User, writer)
	c.rwl.Lock()
	c.remoteWriter[req.User] = p.UUID
	c.rwl.Unlock()
	return nil
}

// 主动推送进程变动
func (c *ClusterClient) pushProcessList(ctx context.Context, writeJSON func(data any) error) {
	writeJSON(model.ClusterMessage{Type: types.ClusterMessageProcessListPush, Data: json.RawMessage(utils.StructToJsonStr(c.processCtlLogic.GetProcessList()))})
	for {
		select {
		case <-ctx.Done():
			return
		default:
			ProcessWaitCond().Wait(context.Background(), func() int64 {
				return ProcessWaitCond().Version.Load()
			})
			writeJSON(model.ClusterMessage{Type: types.ClusterMessageProcessListPush, Data: json.RawMessage(utils.StructToJsonStr(c.processCtlLogic.GetProcessList()))})
		}
	}

}

type TerminalImpl struct {
	write   func(data any) error
	session string
}

func (t *TerminalImpl) Write(p []byte) (n int, err error) {
	if err := t.write(model.ClusterMessage{Type: types.ClusterMessageProcessTerminalData, Session: t.session, Data: p}); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (t *TerminalImpl) Close() error {
	return nil
}

func (c *ClusterClient) processTerminalDisconnect(msg model.ClusterMessage) error {
	var req model.ClusterTerminalRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return err
	}
	p, err := c.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		log.Logger.Warnw("failed to look up process for terminal disconnection", "uuid", req.UUID, "err", err)
		return err
	}
	c.rwl.Lock()
	delete(c.remoteWriter, req.User)
	c.rwl.Unlock()
	p.DeleteWriter(req.User)
	return nil
}

func (c *ClusterClient) processTerminalData(msg model.ClusterMessage) error {
	var req model.ClusterTerminalRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return err
	}
	p, err := c.processCtlLogic.GetProcess(req.UUID)
	if err != nil {
		log.Logger.Warnw("failed to look up process for terminal input", "uuid", req.UUID, "err", err)
		return err
	}
	if p.State.State != types.ProcessStateRunning {
		return errors.New("cannot write terminal input because the process is not running")
	}
	return p.WriteBytes(req.Data)
}
