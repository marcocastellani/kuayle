package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteWorkbookPreservesTextAndUsesNumericCells(t *testing.T) {
	var buffer bytes.Buffer
	require.NoError(t, Write(&buffer, "Commesse", [][]Cell{
		{{Text: "Codice"}, {Text: "Importo"}},
		{{Text: "=2+2 & società <test>"}, Number(1234.5)},
		{{Text: "  COM-10  "}, {}},
	}))
	reader, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	require.NoError(t, err)
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels"} {
		part, err := reader.Open(name)
		require.NoError(t, err, name)
		require.NoError(t, part.Close())
	}
	part, err := reader.Open("xl/worksheets/sheet1.xml")
	require.NoError(t, err)
	defer part.Close()
	var sheet struct {
		Rows []struct {
			Cells []struct {
				Address string  `xml:"r,attr"`
				Type    string  `xml:"t,attr"`
				Text    string  `xml:"is>t"`
				Value   string  `xml:"v"`
				Formula *string `xml:"f"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	input, err := io.ReadAll(part)
	require.NoError(t, err)
	require.NoError(t, xml.Unmarshal(input, &sheet))
	require.Len(t, sheet.Rows, 3)
	require.Equal(t, "A2", sheet.Rows[1].Cells[0].Address)
	require.Equal(t, "inlineStr", sheet.Rows[1].Cells[0].Type)
	require.Equal(t, "=2+2 & società <test>", sheet.Rows[1].Cells[0].Text)
	require.Nil(t, sheet.Rows[1].Cells[0].Formula, "user-entered text must never become an Excel formula")
	require.Equal(t, "B2", sheet.Rows[1].Cells[1].Address)
	require.Equal(t, "1234.5", sheet.Rows[1].Cells[1].Value)
	require.Equal(t, "  COM-10  ", sheet.Rows[2].Cells[0].Text)
	require.Empty(t, sheet.Rows[2].Cells[1].Text)
}
