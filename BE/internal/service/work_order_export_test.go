package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/stretchr/testify/require"
)

type exportWorkOrderStore struct {
	CommercialStore
	workspace, project uuid.UUID
	canReadAmount      bool
}

func (s *exportWorkOrderStore) ListWorkOrders(_ context.Context, workspace, project uuid.UUID) ([]domain.WorkOrder, error) {
	if workspace != s.workspace || project != s.project {
		return nil, ErrInvalidCommercial
	}
	orders := make([]domain.WorkOrder, 0, 100)
	for index := 0; index < 100; index++ {
		order := domain.WorkOrder{
			ProjectID: project, ClientName: "Nord", Model: "fixed", Code: fmt.Sprintf("COM-%03d", index),
			Description: "Hidden column", Status: domain.WorkOrderActive,
		}
		if index%3 == 0 {
			order.ClientName = "Studio"
			order.BudgetStatus = "over_budget"
		}
		if index == 1 {
			order.ClientName = "Studio"
			order.BudgetStatus = "regular"
		}
		if s.canReadAmount {
			amount := int64(index*100 + 50)
			order.AmountCents = &amount
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func TestExportWorkOrdersFiltersEntireResultAndRechecksAuthorization(t *testing.T) {
	store := &exportWorkOrderStore{workspace: uuid.New(), project: uuid.New(), canReadAmount: true}
	svc := NewCommercialService(store)
	query := domain.WorkOrderListQuery{Client: "Studio", Status: domain.WorkOrderActive, Quick: "over_budget"}
	read := func() [][]string {
		t.Helper()
		payload, err := svc.ExportWorkOrders(t.Context(), store.workspace, store.project, query, []string{"amount"}, "it")
		require.NoError(t, err)
		archive, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
		require.NoError(t, err)
		sheet, err := archive.Open("xl/worksheets/sheet1.xml")
		require.NoError(t, err)
		defer sheet.Close()

		var data struct {
			Rows []struct {
				Cells []struct {
					Text  string `xml:"is>t"`
					Value string `xml:"v"`
				} `xml:"c"`
			} `xml:"sheetData>row"`
		}
		require.NoError(t, xml.NewDecoder(sheet).Decode(&data))
		rows := make([][]string, len(data.Rows))
		for i, row := range data.Rows {
			for _, cell := range row.Cells {
				rows[i] = append(rows[i], cell.Text+cell.Value)
			}
		}
		return rows
	}
	withRates := read()
	require.Len(t, withRates, 35, "34 rows from 100 orders, plus the header")
	require.Equal(t, []string{"Codice", "Cliente", "Stato", "Importo (€)"}, withRates[0])
	require.Equal(t, []string{"COM-000", "Studio", "Attiva", "0.5"}, withRates[1])
	require.Equal(t, []string{"COM-099", "Studio", "Attiva", "99.5"}, withRates[34])

	store.canReadAmount = false
	revoked := read()
	require.Len(t, revoked, 35)
	require.Equal(t, []string{"Codice", "Cliente", "Stato"}, revoked[0])
	require.Equal(t, []string{"COM-099", "Studio", "Attiva"}, revoked[34])
}
