package model

import "github.com/lzh-1625/go_process_manager/internal/app/types"

type ClusterRegisterReq struct {
	Name  string `query:"name"`
	Token string `query:"token"`
}

type ClusterMessage struct {
	Type    types.ClusterMessageType `json:"type"`
	Session string                   `json:"session"`
	Data    []byte                   `json:"data,omitempty"`
}

type ClusterProcessOperation struct {
	UUID      int    `json:"uuid"`
	Operation string `json:"operation"`
	User      string `json:"user"`
}

type ClusterProcessResult struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

type ClusterTerminalRequest struct {
	User string `json:"user"`
	UUID int    `json:"uuid"`
	Data []byte `json:"data"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}
