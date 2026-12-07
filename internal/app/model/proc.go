package model

import (
	"time"

	"github.com/lzh-1625/go_process_manager/internal/app/types"
)

type ProcessInfo struct {
	Name               string         `json:"name"`
	UUID               int            `json:"uuid"`
	PID                int            `json:"pid"`
	StartTime          string         `json:"startTime"`
	User               map[string]int `json:"user"`
	Usage              Usage          `json:"usage"`
	State              State          `json:"state"`
	CgroupEnable       bool           `json:"cgroupEnable"`
	MemoryLimit        *float32       `json:"memoryLimit"`
	CpuLimit           *float32       `json:"cpuLimit"`
	Env                []string       `json:"env"`
	Controller         string         `json:"controller"`
	ControlExpiredTime time.Time      `json:"controlExpiredTime"`
	Node               string         `json:"node"`
	Status             *ProcessStatus `json:"status"`
}

type ProcessStatus struct {
	NumThreads                int32  `json:"numThreads"`
	NumFDs                    int32  `json:"numFDs"`
	NumCtxSwitchesVoluntary   int64  `json:"numCtxSwitchesVoluntary"`
	NumCtxSwitchesInvoluntary int64  `json:"numCtxSwitchesInvoluntary"`
	IOReadBytes               uint64 `json:"ioReadBytes"`
	IOWriteBytes              uint64 `json:"ioWriteBytes"`
	Connections               int    `json:"connections"`
	Status                    string `json:"status"`
}

type Usage struct {
	CpuCapacity float64   `json:"cpuCapacity,omitempty"`
	MemCapacity float64   `json:"memCapacity,omitempty"`
	Cpu         []float64 `json:"cpu"`
	Mem         []float64 `json:"mem"`
	Time        []string  `json:"time"`
}

type State struct {
	State types.ProcessState `json:"state"`
	Info  string             `json:"info"`
}
