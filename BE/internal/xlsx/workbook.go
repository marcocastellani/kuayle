// Package xlsx writes a single-sheet workbook with inline text and numeric cells.
package xlsx

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

const sheetNamespace = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
const relationshipNamespace = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"

type Cell struct {
	Text     string
	number   float64
	isNumber bool
}

func Number(value float64) Cell {
	return Cell{number: value, isNumber: true}
}

func Write(target io.Writer, sheetName string, rows [][]Cell) (err error) {
	if len(rows) > 1_048_576 {
		return errors.New("xlsx worksheet has too many rows")
	}
	archive := zip.NewWriter(target)
	defer func() { err = errors.Join(err, archive.Close()) }()

	for _, part := range []struct{ path, contents string }{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRelations},
		{"xl/_rels/workbook.xml.rels", workbookRelations},
	} {
		writer, err := archive.Create(part.path)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(writer, xml.Header+part.contents); err != nil {
			return err
		}
	}
	book, err := archive.Create("xl/workbook.xml")
	if err != nil {
		return err
	}
	if err := writeWorkbookMetadata(book, sheetName); err != nil {
		return err
	}
	sheet, err := archive.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return err
	}
	return writeSheet(sheet, rows)
}

const contentTypes = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
  <Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`

const rootRelations = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="` + relationshipNamespace + `/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`

const workbookRelations = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="` + relationshipNamespace + `/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`

func writeWorkbookMetadata(w io.Writer, name string) error {
	if _, err := io.WriteString(w, xml.Header+`<workbook xmlns="`+sheetNamespace+`" xmlns:r="`+relationshipNamespace+`"><sheets><sheet name="`); err != nil {
		return err
	}
	if err := xml.EscapeText(w, []byte(name)); err != nil {
		return err
	}
	_, err := io.WriteString(w, `" sheetId="1" r:id="rId1"/></sheets></workbook>`)
	return err
}

func writeSheet(w io.Writer, rows [][]Cell) error {
	if _, err := io.WriteString(w, xml.Header+`<worksheet xmlns="`+sheetNamespace+`"><sheetData>`); err != nil {
		return err
	}
	for i, row := range rows {
		if len(row) > 16_384 {
			return errors.New("xlsx worksheet has too many columns")
		}
		number := strconv.Itoa(i + 1)
		if _, err := io.WriteString(w, `<row r="`+number+`">`); err != nil {
			return err
		}
		for j, cell := range row {
			if err := writeCell(w, columnAddress(j+1)+number, cell); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(w, "</row>"); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "</sheetData></worksheet>")
	return err
}

func columnAddress(number int) string {
	var letters [3]byte
	i := len(letters)
	for number > 0 {
		number--
		i--
		letters[i] = byte('A' + number%26)
		number /= 26
	}
	return string(letters[i:])
}

var encodedExcelText = regexp.MustCompile(`_x[0-9A-Fa-f]{4}_`)

func excelText(value string) string {
	value = encodedExcelText.ReplaceAllStringFunc(value, func(match string) string { return "_x005F_" + match[1:] })
	var result strings.Builder
	result.Grow(len(value))
	for _, character := range value {
		if (character < ' ' && character != '\t' && character != '\n' && character != '\r') || character == '\ufffe' || character == '\uffff' {
			fmt.Fprintf(&result, "_x%04X_", character)
		} else {
			result.WriteRune(character)
		}
	}
	return result.String()
}

func writeCell(w io.Writer, address string, cell Cell) error {
	if cell.isNumber {
		value := strconv.FormatFloat(cell.number, 'f', -1, 64)
		_, err := io.WriteString(w, `<c r="`+address+`"><v>`+value+`</v></c>`)
		return err
	}
	if _, err := io.WriteString(w, `<c r="`+address+`" t="inlineStr"><is><t xml:space="preserve">`); err != nil {
		return err
	}
	if err := xml.EscapeText(w, []byte(excelText(cell.Text))); err != nil {
		return err
	}
	_, err := io.WriteString(w, "</t></is></c>")
	return err
}
