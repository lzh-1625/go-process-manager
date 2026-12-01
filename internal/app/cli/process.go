package cli

import (
	"context"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/lzh-1625/go_process_manager/internal/app/types"
	"github.com/olekukonko/tablewriter"
	"golang.org/x/term"
)

type ProcessCli struct {
	uri string
}

func NewProcessCli() *ProcessCli {
	return &ProcessCli{}
}

func (p *ProcessCli) GetList() error {
	result, err := Get[[]model.ProcessInfo]("/api/processes", nil)
	checkError(err)
	table := tablewriter.NewWriter(os.Stdout)

	table.Header([]string{
		"NAME",
		"UUID",
		"STATUS",
		"USER",
		"CPU",
		"MEMORY",
		"START TIME",
	})

	getStateString := func(state types.ProcessState) string {
		switch state {
		case types.ProcessStateStarting:
			return "Starting"
		case types.ProcessStateRunning:
			return "Running"
		case types.ProcessStateStopped:
			return "Stopped"
		case types.ProcessStateStopping:
			return "Stopping"
		case types.ProcessStateWarning:
			return "Warning"
		default:
			return "Unknown"
		}
	}

	getCPUUsageString := func(usage []float64) string {
		if len(usage) == 0 {
			return "-"
		}
		return fmt.Sprintf("%f%%", usage[len(usage)-1])
	}
	getMemoryUsageString := func(usage []float64) string {
		if len(usage) == 0 {
			return "-"
		}

		return formatBytes(int64(usage[len(usage)-1]) * 1024)
	}
	for _, process := range *result {
		table.Append([]string{
			process.Name,
			strconv.Itoa(process.UUID),
			getStateString(process.State.State),
			strings.Join(slices.Collect(maps.Keys(process.User)), ":"),
			getCPUUsageString(process.Usage.Cpu),
			getMemoryUsageString(process.Usage.Mem),
			process.StartTime,
		})
	}

	table.Render()
	return nil
}

func formatBytes(bytes int64) string {
	if bytes == 0 {
		return "0B"
	}

	units := []string{"B", "K", "M", "G", "T", "P"}
	level := math.Floor(math.Log(float64(bytes)) / math.Log(1024))
	if int(level) >= len(units) {
		level = float64(len(units) - 1)
	}

	size := float64(bytes) / math.Pow(1024, level)
	return fmt.Sprintf("%.2f%s", size, units[int(level)])
}

func (p *ProcessCli) Exec(name string) error {
	proc := p.getProcess(name)
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	checkError(err)
	u := url.URL{
		Scheme: "ws",
		Host:   config.CF.Listen,
		Path:   "/api/ws",
		RawQuery: url.Values{
			"uuid": {strconv.Itoa(proc.UUID)},
			"cols": {strconv.Itoa(width)},
			"rows": {strconv.Itoa(height)},
		}.Encode(),
	}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), http.Header{
		"Authorization": {"bearer " + GetJwt()},
	})
	checkError(err)
	defer conn.Close()
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	checkError(err)
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		defer cancel()
		// websocket -> stdout
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				return
			}

			_, err = os.Stdout.Write(message)
			if err != nil {
				return
			}
		}

	}()
	go func() {
		defer cancel()
		// stdin -> websocket
		buf := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				return
			}
			// ctrl + d
			if n == 1 && buf[0] == '\x04' {
				return
			}
			err = conn.WriteMessage(websocket.BinaryMessage, buf[:n])
			if err != nil {
				return
			}
		}
	}()

	<-ctx.Done()
	return nil
}

func (p *ProcessCli) Start(name string) {
	proc := p.getProcess(name)
	_, err := Post[struct{}]("/api/processes/start", map[string]any{"uuid": proc.UUID})
	checkError(err)
}

func (p *ProcessCli) Stop(name string) {
	proc := p.getProcess(name)
	_, err := Post[struct{}]("/api/processes/stop", map[string]int{"uuid": proc.UUID})
	checkError(err)
}

func (p *ProcessCli) getProcess(name string) *model.Process {
	proc, err := Get[model.Process]("/api/processes/configs", map[string]string{"name": name})
	if proc == nil || proc.UUID == 0 || err != nil {
		fmt.Printf("Failed: Process named \"%s\" not found\n", name)
		os.Exit(0)
	}
	return proc
}
