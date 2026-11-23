package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/internal/app/logic"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
)

type MetricAPI struct {
	metricLogic *logic.MetricLogic
}

func NewMetricAPI(metricLogic *logic.MetricLogic) *MetricAPI {
	return &MetricAPI{
		metricLogic: metricLogic,
	}
}

func (m *MetricAPI) GetPerformceUsage(ctx *echo.Context) error {
	result, err := m.metricLogic.GetPerformceUsage()
	if err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, model.Response[*model.PerformceUsage]{
		Data:    result,
		Message: "success",
		Code:    0,
	})
}

func (m *MetricAPI) GetLogicStatsticMetric(ctx *echo.Context) error {
	var req struct {
		DateType int `query:"dateType"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, model.Response[*model.LogStatsticMetric]{
		Data:    m.metricLogic.GetLogMetric(req.DateType),
		Message: "success",
		Code:    0,
	})
}
