package logic

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/process"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
	"github.com/lzh-1625/go_process_manager/log"
	"github.com/robfig/cron/v3"
)

type TaskJob struct {
	Cron       *cron.Cron         `json:"-"`
	TaskConfig *model.Task        `json:"task"`
	Running    bool               `json:"running"`
	Cancel     context.CancelFunc `json:"-"`
	StartTime  time.Time          `json:"startTime"`
	EndTime    time.Time          `json:"endTime"`

	eventLogic      *EventLogic
	processCtlLogic *ProcessCtlLogic
	taskLogic       *TaskLogic
}

func NewTaskJob(data *model.Task, eventLogic *EventLogic, processCtlLogic *ProcessCtlLogic, taskLogic *TaskLogic) (*TaskJob, error) {
	tj := &TaskJob{
		TaskConfig:      data,
		StartTime:       time.Now(),
		eventLogic:      eventLogic,
		processCtlLogic: processCtlLogic,
		taskLogic:       taskLogic,
	}
	if data.Enable {
		if err := tj.initCronHandle(); err != nil {
			log.Logger.Warnw("cron task start failed", "err", err, "task", data.ID)
		}
	}
	return tj, nil
}

func (t *TaskJob) Run(ctx context.Context) (err error) {
	logger := log.Logger.With("taskID", t.TaskConfig.ID)
	if ctx.Value(types.CtxTaskTraceID{}) == nil {
		ctx = context.WithValue(ctx, types.CtxTaskTraceID{}, uuid.NewString())
	}
	var user, tarceID string
	if v, ok := ctx.Value(types.CtxTaskUser{}).(string); ok {
		user = v
	}
	if v, ok := ctx.Value(types.CtxTaskTraceID{}).(string); ok {
		tarceID = v
	}
	t.eventLogic.Create(t.TaskConfig.Name, user, types.EventTaskStart, "traceID", tarceID)
	defer func() {
		t.eventLogic.Create(t.TaskConfig.Name, user, types.EventTaskStop, "traceID", tarceID, "success", strconv.FormatBool(err == nil), "time", time.Since(t.StartTime).String())
	}()
	logger = logger.With("traceID", ctx.Value(types.CtxTaskTraceID{}).(string))
	t.Running = true
	t.StartTime = time.Now()
	TaskWaitCond().Trigger()
	defer func() {
		t.Running = false
		TaskWaitCond().Trigger()
	}()

	proc, err := t.processCtlLogic.GetProcess(t.TaskConfig.OperationTarget)
	if err != nil {
		logger.Debugw("process not found, task execution failed")
		return err
	}

	var ok bool
	// check if the condition is satisfied
	if t.TaskConfig.Condition == types.TaskCondPass || t.TaskConfig.ProcessID == 0 {
		ok = true
	} else {
		ok = conditionHandle[t.TaskConfig.Condition](t.TaskConfig, proc)
	}
	logger.Debugw("task condition check", "pass", ok)
	if !ok {
		return
	}
	// execute operation
	logger.Infow("task execute started")
	if !operationHandle[t.TaskConfig.Operation](t.TaskConfig, proc) {
		logger.Warnw("task execution failed")
		return errors.New("task execution failed")
	}
	logger.Infow("task execution success", "target", t.TaskConfig.OperationTarget)

	if t.TaskConfig.NextID != nil {
		var nextTask *TaskJob
		nextTask, err = t.taskLogic.getTaskJob(*t.TaskConfig.NextID)
		if err != nil {
			logger.Warnw("cannot get next node, task execution failed", "nextID", t.TaskConfig.NextID)
			return err
		}
		select {
		case <-ctx.Done():
			logger.Infow("task flow manually ended")
		default:
			logger.Debugw("execute next node", "nextID", t.TaskConfig.NextID)
			if nextTask.Running {
				logger.Warnw("next node is running, task execution failed", "nextID", t.TaskConfig.NextID)
				return
			}
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			nextTask.Cancel = cancel
			return nextTask.Run(ctx)
		}
	} else {
		logger.Infow("task flow ended")
	}
	return
}

func (t *TaskJob) initCronHandle() error {
	cp := cron.NewParser(
		cron.SecondOptional |
			cron.Minute |
			cron.Hour |
			cron.Dom |
			cron.Month |
			cron.Dow,
	)
	if _, err := cp.Parse(t.TaskConfig.CronExpression); err != nil { // cron expression validation
		log.Logger.Errorw("cron parse failed", "cron", t.TaskConfig.CronExpression, "err", err)
		return err
	}
	c := cron.New(cron.WithParser(cp))
	_, err := c.AddFunc(t.TaskConfig.CronExpression, func() {
		log.Logger.Infow("cron task start")
		if t.Running {
			log.Logger.Infow("task is running, skip current task")
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		t.Cancel = cancel
		t.Run(ctx)
		log.Logger.Infow("cron task ended")
	})
	if err != nil {
		return err
	}
	c.Start()
	t.Cron = c
	return nil
}

func (t *TaskJob) EditStatus(status bool) error {
	if t.Cron != nil { // stop cron
		t.Cron.Stop()
	}
	if status { // start cron
		if err := t.initCronHandle(); err != nil {
			return err
		}
	}
	return nil
}

type conditionFunc func(data *model.Task, proc *process.Process) bool

var conditionHandle = map[types.Condition]conditionFunc{
	types.TaskCondRunning: func(data *model.Task, proc *process.Process) bool {
		return proc.State.State == types.ProcessStateRunning
	},
	types.TaskCondNotRunning: func(data *model.Task, proc *process.Process) bool {
		state := proc.State.State
		return state != types.ProcessStateRunning && state != types.ProcessStateStarting
	},
	types.TaskCondException: func(data *model.Task, proc *process.Process) bool {
		return proc.State.State == types.ProcessStateWarning
	},
}

// execute operation, return result whether successfully
type operationFunc func(*model.Task, *process.Process) bool

var operationHandle = map[types.TaskOperation]operationFunc{
	types.TaskRestart: func(t *model.Task, p *process.Process) bool {
		if p.State.State == types.ProcessStateStopping || p.State.State == types.ProcessStateStarting {
			return false
		}
		p.Kill()
		return p.Start() == nil
	},
	types.TaskStart: func(data *model.Task, proc *process.Process) bool {
		state := proc.State.State
		if state == types.ProcessStateRunning || state == types.ProcessStateStarting {
			log.Logger.Debugw("process is running", "proc", proc.Name)
			return false
		}
		proc.Start()
		return true
	},

	types.TaskStartWaitDone: func(data *model.Task, proc *process.Process) bool {
		state := proc.State.State
		if state == types.ProcessStateRunning || state == types.ProcessStateStarting {
			log.Logger.Debugw("process is running", "proc", proc.Name)
			return false
		}
		if err := proc.Start(); err != nil {
			log.Logger.Debugw("process start failed", "proc", proc.Name)
			return false
		}
		select {
		case <-proc.StopChan:
			log.Logger.Debugw("process stopped, task completed", "proc", proc.Name)
			return true
		case <-time.After(time.Second * time.Duration(config.CF.TaskTimeout)):
			log.Logger.Errorw("task timeout")
			return false
		}
	},

	types.TaskStop: func(data *model.Task, proc *process.Process) bool {
		if proc.State.State != types.ProcessStateRunning {
			log.Logger.Debugw("process is not running", "proc", proc.Name)
			return false
		}
		log.Logger.Debugw("async stop task", "proc", proc.Name)
		go proc.Kill()
		return true
	},

	types.TaskStopWaitDone: func(data *model.Task, proc *process.Process) bool {
		if proc.State.State != types.ProcessStateRunning {
			log.Logger.Debugw("process is not running", "proc", proc.Name)
			return false
		}
		log.Logger.Debugw("stop task and wait done", "proc", proc.Name)
		return proc.Kill() == nil
	},
}
