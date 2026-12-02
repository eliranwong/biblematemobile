package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

const Watermark = "\n\n---\n\n[BibleMate AI](https://github.com/eliranwong/biblemate)\n\n[Eliran Wong](https://github.com/eliranwong)\n\n© 2025-2026"

func SaveTXT(path, content string) error {
	return os.WriteFile(path, []byte(content+Watermark), 0644)
}

// SaveDOCX writes a pure-Go OOXML .docx file without external pandoc dependencies.
func SaveDOCX(path, content string) error {
	full := content + Watermark
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	addFile := func(name, data string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(data))
		return err
	}

	_ = addFile("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`)

	_ = addFile("_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`)

	var docBody strings.Builder
	for _, line := range strings.Split(full, "\n") {
		var esc bytes.Buffer
		_ = xml.EscapeText(&esc, []byte(line))
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			trimmed := strings.TrimLeft(line, "# ")
			var hEsc bytes.Buffer
			_ = xml.EscapeText(&hEsc, []byte(trimmed))
			docBody.WriteString(fmt.Sprintf(`<w:p><w:r><w:rPr><w:b/><w:sz w:val="28"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, hEsc.String()))
		} else {
			docBody.WriteString(fmt.Sprintf(`<w:p><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, esc.String()))
		}
	}

	docXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>%s<w:sectPr/></w:body>
</w:document>`, docBody.String())

	if err := addFile("word/document.xml", docXML); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0644)
}

func SaveXLSX(path string, headers []string, rows [][]string, sheetName string) error {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	if sheetName == "" {
		sheetName = "Sheet1"
	}
	if len(sheetName) > 31 {
		sheetName = sheetName[:31]
	}
	idx, err := f.NewSheet(sheetName)
	if err == nil {
		f.SetActiveSheet(idx)
		if sheetName != "Sheet1" {
			_ = f.DeleteSheet("Sheet1")
		}
	}

	boldStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Vertical: "top"},
	})
	wrapStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"},
	})

	for colIdx, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		_ = f.SetCellValue(sheetName, cell, h)
		_ = f.SetCellStyle(sheetName, cell, cell, boldStyle)
	}
	for rowIdx, row := range rows {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			_ = f.SetCellValue(sheetName, cell, val)
			_ = f.SetCellStyle(sheetName, cell, cell, wrapStyle)
		}
	}
	_ = f.SetPanes(sheetName, &excelize.Panes{Freeze: true, Split: false, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	return f.SaveAs(path)
}
