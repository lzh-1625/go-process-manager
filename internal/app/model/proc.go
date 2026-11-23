package model

import (
	"time"

	"github.com/lzh-1625/go_process_manager/internal/app/types"
)

type ProcessInfo struct {
	Name               string         `json:"name"`
	UUID               int            `json:"uuid"`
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
