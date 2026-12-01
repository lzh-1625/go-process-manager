package cli

import (
	"os"
	"strconv"

	"github.com/lzh-1625/go_process_manager/internal/app/model"
	"github.com/olekukonko/tablewriter"
)

type TaskCli struct{}

func NewTaskCli() *TaskCli {
	return &TaskCli{}
}

func (t *TaskCli) GetList() {
	result, err := Get[[]model.TaskVo]("/api/tasks", nil)

	checkError(err)

	table := tablewriter.NewWriter(os.Stdout)
	table.Header([]string{
		"ID",
		"NAME",
		"CRON",
		"START TIME",
		"RUNNING",
	})

	for _, task := range *result {
		table.Append([]string{
			strconv.Itoa(task.ID),
			task.Name,
			task.CronExpression,
			task.StartTime,
			strconv.FormatBool(task.Running),
		})
	}

	table.Render()
}

func (t *TaskCli) Delete(id int) {
	_, err := Delete[struct{}]("/api/tasks/"+strconv.Itoa(id), nil)
	checkError(err)
}

func (t *TaskCli) Start(id int) {
	_, err := Post[struct{}]("/api/tasks/"+strconv.Itoa(id)+"/start", nil)
	checkError(err)
}

func (t *TaskCli) Stop(id int) {
	_, err := Post[struct{}]("/api/tasks/"+strconv.Itoa(id)+"/stop", nil)
	checkError(err)
}
