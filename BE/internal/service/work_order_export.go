package service

import (
	"bytes"
	"context"
	"math"
	"slices"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/xlsx"
)

type sheetLabel struct{ en, it, zhCN, zhTW string }

func (l sheetLabel) localize(locale string) string {
	switch locale {
	case "it":
		return l.it
	case "zh-CN":
		return l.zhCN
	case "zh-TW":
		return l.zhTW
	default:
		return l.en
	}
}

type workOrderSheetColumn struct {
	id        string
	header    sheetLabel
	hasAccess func(domain.WorkOrder) bool
	value     func(domain.WorkOrder, string) xlsx.Cell
}

func textCell(value string) xlsx.Cell { return xlsx.Cell{Text: value} }

func sheetStatus(status domain.WorkOrderStatus, locale string) string {
	var label sheetLabel
	switch status {
	case domain.WorkOrderDraft:
		label = sheetLabel{"Draft", "Bozza", "草稿", "草稿"}
	case domain.WorkOrderActive:
		label = sheetLabel{"Active", "Attiva", "进行中", "進行中"}
	case domain.WorkOrderSuspended:
		label = sheetLabel{"Suspended", "Sospesa", "已暂停", "已暫停"}
	case domain.WorkOrderClosed:
		label = sheetLabel{"Closed", "Chiusa", "已关闭", "已關閉"}
	}
	return label.localize(locale)
}

// sheetBudgetStatus uses the thresholds of the list: regular below 80%,
// attention up to 100% and exceeded beyond. Without a budget it is empty.
func sheetBudgetStatus(status, locale string) string {
	switch status {
	case "regular":
		return (sheetLabel{"On track", "Regolare", "正常", "正常"}).localize(locale)
	case "attention":
		return (sheetLabel{"Attention", "Attenzione", "需关注", "需關注"}).localize(locale)
	case "over_budget":
		return (sheetLabel{"Budget exceeded", "Budget superato", "超出预算", "超出預算"}).localize(locale)
	default:
		return ""
	}
}

func sheetModel(model, locale string) string {
	switch model {
	case "fixed":
		return (sheetLabel{"Fixed price", "A corpo", "固定价格", "固定價格"}).localize(locale)
	case "hourly":
		return (sheetLabel{"Hourly", "A consumo", "按小时", "按小時"}).localize(locale)
	case "internal":
		return (sheetLabel{"Internal", "Interna", "内部", "內部"}).localize(locale)
	default:
		return ""
	}
}

func sheetBilling(status, locale string) string {
	switch status {
	case "not_billable":
		return (sheetLabel{"Not billable", "Non fatturabile", "不可开票", "不可開票"}).localize(locale)
	case "unbilled", "not_billed":
		return (sheetLabel{"Unbilled", "Da fatturare", "未开票", "未開票"}).localize(locale)
	case "partially_billed":
		return (sheetLabel{"Partially billed", "Parzialmente fatturata", "部分开票", "部分開票"}).localize(locale)
	case "billed":
		return (sheetLabel{"Billed", "Fatturata", "已开票", "已開票"}).localize(locale)
	default:
		return status
	}
}

var workOrderSheetColumns = []workOrderSheetColumn{
	{id: "code", header: sheetLabel{"Code", "Codice", "编号", "編號"}, value: func(order domain.WorkOrder, _ string) xlsx.Cell {
		return textCell(order.Code)
	}},
	{id: "client", header: sheetLabel{"Customer", "Cliente", "客户", "客戶"}, value: func(order domain.WorkOrder, locale string) xlsx.Cell {
		if order.ClientName != "" {
			return textCell(order.ClientName)
		}
		return textCell(sheetModel("internal", locale))
	}},
	{id: "status", header: sheetLabel{"Status", "Stato", "状态", "狀態"}, value: func(order domain.WorkOrder, locale string) xlsx.Cell {
		return textCell(sheetStatus(order.Status, locale))
	}},
	{id: "description", header: sheetLabel{"Description", "Descrizione", "描述", "描述"}, value: func(order domain.WorkOrder, _ string) xlsx.Cell {
		return textCell(order.Description)
	}},
	{id: "project", header: sheetLabel{"Project", "Progetto", "项目", "專案"}, value: func(order domain.WorkOrder, _ string) xlsx.Cell {
		return textCell(order.ProjectName)
	}},
	{id: "model", header: sheetLabel{"Commercial model", "Modello commerciale", "商业模式", "商業模式"}, value: func(order domain.WorkOrder, locale string) xlsx.Cell {
		return textCell(sheetModel(order.Model, locale))
	}},
	{id: "due_on", header: sheetLabel{"Due date", "Scadenza", "截止日期", "截止日期"}, value: func(order domain.WorkOrder, _ string) xlsx.Cell {
		if order.DueOn != nil {
			return textCell(*order.DueOn)
		}
		return xlsx.Cell{}
	}},
	{id: "amount", header: sheetLabel{"Amount (€)", "Importo (€)", "金额（欧元）", "金額（歐元）"},
		hasAccess: func(order domain.WorkOrder) bool { return order.AmountCents != nil },
		value: func(order domain.WorkOrder, _ string) xlsx.Cell {
			if order.AmountCents != nil {
				return xlsx.Number(float64(*order.AmountCents) / 100)
			}
			return xlsx.Cell{}
		}},
	{id: "progress", header: sheetLabel{"Actual hours", "Ore consuntivate", "实际工时", "實際工時"},
		hasAccess: func(order domain.WorkOrder) bool { return order.ConsumedMinutes != nil },
		value: func(order domain.WorkOrder, _ string) xlsx.Cell {
			if order.ConsumedMinutes != nil {
				return xlsx.Number(float64(*order.ConsumedMinutes) / 60)
			}
			return xlsx.Cell{}
		}},
	// The list's progress column shows hours against the budget, the
	// consumption and its status; the file keeps those as separate columns.
	{id: "progress", header: sheetLabel{"Budget hours", "Budget ore", "预算工时", "預算工時"},
		hasAccess: func(order domain.WorkOrder) bool { return order.ConsumedMinutes != nil },
		value: func(order domain.WorkOrder, _ string) xlsx.Cell {
			if order.BudgetMinutes != nil {
				return xlsx.Number(float64(*order.BudgetMinutes) / 60)
			}
			return xlsx.Cell{}
		}},
	{id: "progress", header: sheetLabel{"Consumption (%)", "Consumo (%)", "消耗（%）", "消耗（%）"},
		hasAccess: func(order domain.WorkOrder) bool { return order.ConsumedMinutes != nil },
		value: func(order domain.WorkOrder, _ string) xlsx.Cell {
			if order.BudgetMinutes != nil && *order.BudgetMinutes > 0 && order.ConsumedMinutes != nil {
				return xlsx.Number(math.Round(float64(*order.ConsumedMinutes) * 100 / float64(*order.BudgetMinutes)))
			}
			return xlsx.Cell{}
		}},
	{id: "progress", header: sheetLabel{"Budget status", "Stato budget", "预算状态", "預算狀態"},
		hasAccess: func(order domain.WorkOrder) bool { return order.ConsumedMinutes != nil },
		value: func(order domain.WorkOrder, locale string) xlsx.Cell {
			return textCell(sheetBudgetStatus(order.BudgetStatus, locale))
		}},
	{id: "planned", header: sheetLabel{"Planned hours", "Ore pianificate", "计划工时", "計畫工時"},
		hasAccess: func(order domain.WorkOrder) bool { return order.PlannedMinutes != nil },
		value: func(order domain.WorkOrder, _ string) xlsx.Cell {
			if order.PlannedMinutes != nil {
				return xlsx.Number(float64(*order.PlannedMinutes) / 60)
			}
			return xlsx.Cell{}
		}},
	{id: "available", header: sheetLabel{"Available hours", "Ore disponibili", "可用工时", "可用工時"},
		hasAccess: func(order domain.WorkOrder) bool { return order.AvailableMinutes != nil },
		value: func(order domain.WorkOrder, _ string) xlsx.Cell {
			if order.AvailableMinutes != nil {
				return xlsx.Number(float64(*order.AvailableMinutes) / 60)
			}
			return xlsx.Cell{}
		}},
	{id: "billing", header: sheetLabel{"Billing", "Fatturazione", "开票", "開票"},
		hasAccess: func(order domain.WorkOrder) bool { return order.BillingStatus != "" },
		value: func(order domain.WorkOrder, locale string) xlsx.Cell {
			return textCell(sheetBilling(order.BillingStatus, locale))
		}},
}

// ExportWorkOrders selects current authorized rows through the same query as
// the list. Requested optional columns can only narrow the server projection.
func (s *CommercialService) ExportWorkOrders(ctx context.Context, ws, project uuid.UUID, query domain.WorkOrderListQuery, requested []string, locale string) ([]byte, error) {
	if len(requested) > len(workOrderSheetColumns) {
		return nil, ErrInvalidCommercial
	}
	for _, name := range requested {
		if !slices.ContainsFunc(workOrderSheetColumns, func(col workOrderSheetColumn) bool { return col.id == name }) {
			return nil, ErrInvalidCommercial
		}
	}
	orders, err := s.ListFilteredWorkOrders(ctx, ws, project, query)
	if err != nil {
		return nil, err
	}
	columns := append([]workOrderSheetColumn{}, workOrderSheetColumns[:3]...)
	for _, column := range workOrderSheetColumns[3:] {
		if !slices.Contains(requested, column.id) {
			continue
		}
		if column.hasAccess == nil || slices.ContainsFunc(orders, column.hasAccess) {
			columns = append(columns, column)
		}
	}

	rows := make([][]xlsx.Cell, 1, len(orders)+1)
	for _, column := range columns {
		rows[0] = append(rows[0], textCell(column.header.localize(locale)))
	}
	for _, order := range orders {
		row := make([]xlsx.Cell, 0, len(columns))
		for _, column := range columns {
			row = append(row, column.value(order, locale))
		}
		rows = append(rows, row)
	}
	sheetName := (sheetLabel{"Work orders", "Commesse", "项目订单", "專案訂單"}).localize(locale)
	var buf bytes.Buffer
	if err := xlsx.Write(&buf, sheetName, rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
