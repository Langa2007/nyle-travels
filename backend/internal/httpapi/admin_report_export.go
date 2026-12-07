package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	adminReportXLSXContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	adminReportPDFContentType  = "application/pdf"
)

type adminReportSection struct {
	title   string
	columns []string
	rows    []map[string]any
}

func renderAdminReport(reportType, format string, data any) ([]byte, string, string, error) {
	sections, err := adminReportSections(reportType, data)
	if err != nil {
		return nil, "", "", err
	}

	switch strings.ToLower(format) {
	case "excel", "xlsx":
		content, err := renderAdminReportXLSX(reportType, sections)
		return content, adminReportXLSXContentType, "xlsx", err
	case "pdf":
		content, err := renderAdminReportPDF(reportType, sections)
		return content, adminReportPDFContentType, "pdf", err
	default:
		return nil, "", "", fmt.Errorf("unsupported admin report format %q", format)
	}
}

func adminReportSections(reportType string, data any) ([]adminReportSection, error) {
	report, ok := data.(map[string]any)
	if !ok {
		return nil, errors.New("admin report data must be an object")
	}
	dailyValue, exists := report["daily"]
	if !exists {
		return nil, errors.New("admin report data is missing daily rows")
	}
	daily, err := adminReportRows(dailyValue)
	if err != nil {
		return nil, fmt.Errorf("invalid daily report rows: %w", err)
	}

	dailyColumns := []string{}
	totalsColumns := []string{}
	switch reportType {
	case "revenue":
		dailyColumns = []string{"date", "bookings", "transactions", "revenue", "refunds", "avg_transaction"}
		totalsColumns = []string{"total_revenue", "total_refunds", "total_transactions"}
	case "bookings":
		dailyColumns = []string{"date", "bookings", "revenue"}
	case "users":
		dailyColumns = []string{"date", "users", "verified_users"}
	default:
		return nil, fmt.Errorf("unsupported admin report type %q", reportType)
	}

	sections := []adminReportSection{{
		title:   "Daily",
		columns: adminReportColumns(daily, dailyColumns),
		rows:    daily,
	}}
	if reportType == "revenue" {
		totalsValue, exists := report["totals"]
		if !exists {
			return nil, errors.New("revenue report data is missing totals")
		}
		totals, ok := totalsValue.(map[string]any)
		if !ok {
			return nil, errors.New("revenue report totals must be an object")
		}
		sections = append(sections, adminReportSection{
			title:   "Totals",
			columns: adminReportColumns([]map[string]any{totals}, totalsColumns),
			rows:    []map[string]any{totals},
		})
	}
	return sections, nil
}

func adminReportRows(value any) ([]map[string]any, error) {
	if value == nil {
		return nil, nil
	}
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, errors.New("expected an array")
	}
	rows := make([]map[string]any, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		row, ok := v.Index(i).Interface().(map[string]any)
		if !ok {
			return nil, fmt.Errorf("row %d must be an object", i)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func adminReportColumns(rows []map[string]any, preferred []string) []string {
	found := make(map[string]bool)
	for _, row := range rows {
		for key := range row {
			found[key] = true
		}
	}
	columns := make([]string, 0, len(found)+len(preferred))
	for _, key := range preferred {
		columns = append(columns, key)
		delete(found, key)
	}
	extra := make([]string, 0, len(found))
	for key := range found {
		extra = append(extra, key)
	}
	sort.Strings(extra)
	return append(columns, extra...)
}

func renderAdminReportXLSX(reportType string, sections []adminReportSection) ([]byte, error) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	files := []struct {
		name string
		body string
	}{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="` + xmlEscape(adminReportTitle(reportType)) + `" sheetId="1" r:id="rId1"/></sheets>
</workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`},
	}
	for _, file := range files {
		if err := writeZipFile(writer, file.name, file.body); err != nil {
			_ = writer.Close()
			return nil, err
		}
	}
	sheet, err := adminReportWorksheet(reportType, sections)
	if err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err := writeZipFile(writer, "xl/worksheets/sheet1.xml", sheet); err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func adminReportWorksheet(reportType string, sections []adminReportSection) (string, error) {
	var out strings.Builder
	out.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	out.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	rowIndex := 1
	out.WriteString(`<row r="1">`)
	writeXLSXCell(&out, "A1", adminReportTitle(reportType))
	out.WriteString(`</row>`)
	rowIndex++
	for _, section := range sections {
		rowIndex++
		out.WriteString(`<row r="` + strconv.Itoa(rowIndex) + `">`)
		writeXLSXCell(&out, "A"+strconv.Itoa(rowIndex), section.title)
		out.WriteString(`</row>`)
		rowIndex++
		out.WriteString(`<row r="` + strconv.Itoa(rowIndex) + `">`)
		for col, heading := range section.columns {
			writeXLSXCell(&out, xlsxColumnName(col+1)+strconv.Itoa(rowIndex), heading)
		}
		out.WriteString(`</row>`)
		for _, record := range section.rows {
			rowIndex++
			out.WriteString(`<row r="` + strconv.Itoa(rowIndex) + `">`)
			for col, heading := range section.columns {
				if value, ok := record[heading]; ok {
					if err := writeXLSXValueCell(&out, xlsxColumnName(col+1)+strconv.Itoa(rowIndex), value); err != nil {
						return "", err
					}
				}
			}
			out.WriteString(`</row>`)
		}
	}
	out.WriteString(`</sheetData></worksheet>`)
	return out.String(), nil
}

func writeXLSXValueCell(out *strings.Builder, ref string, value any) error {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case bool:
		out.WriteString(`<c r="` + ref + `" t="b"><v>`)
		out.WriteString(strconv.FormatBool(v))
		out.WriteString(`</v></c>`)
	case string:
		writeXLSXCell(out, ref, v)
	case []byte:
		writeXLSXCell(out, ref, string(v))
	case time.Time:
		writeXLSXCell(out, ref, v.Format(time.RFC3339))
	case int:
		writeXLSXNumberCell(out, ref, strconv.Itoa(v))
	case int8:
		writeXLSXNumberCell(out, ref, strconv.FormatInt(int64(v), 10))
	case int16:
		writeXLSXNumberCell(out, ref, strconv.FormatInt(int64(v), 10))
	case int32:
		writeXLSXNumberCell(out, ref, strconv.FormatInt(int64(v), 10))
	case int64:
		writeXLSXNumberCell(out, ref, strconv.FormatInt(v, 10))
	case uint:
		writeXLSXNumberCell(out, ref, strconv.FormatUint(uint64(v), 10))
	case uint8:
		writeXLSXNumberCell(out, ref, strconv.FormatUint(uint64(v), 10))
	case uint16:
		writeXLSXNumberCell(out, ref, strconv.FormatUint(uint64(v), 10))
	case uint32:
		writeXLSXNumberCell(out, ref, strconv.FormatUint(uint64(v), 10))
	case uint64:
		writeXLSXNumberCell(out, ref, strconv.FormatUint(v, 10))
	case float32:
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			writeXLSXCell(out, ref, fmt.Sprint(v))
		} else {
			writeXLSXNumberCell(out, ref, strconv.FormatFloat(float64(v), 'f', -1, 32))
		}
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			writeXLSXCell(out, ref, fmt.Sprint(v))
		} else {
			writeXLSXNumberCell(out, ref, strconv.FormatFloat(v, 'f', -1, 64))
		}
	default:
		writeXLSXCell(out, ref, fmt.Sprint(value))
	}
	return nil
}

func writeXLSXCell(out *strings.Builder, ref, value string) {
	out.WriteString(`<c r="` + ref + `" t="inlineStr"><is><t xml:space="preserve">`)
	out.WriteString(xmlEscape(value))
	out.WriteString(`</t></is></c>`)
}

func writeXLSXNumberCell(out *strings.Builder, ref, value string) {
	out.WriteString(`<c r="` + ref + `" t="n"><v>` + value + `</v></c>`)
}

func xlsxColumnName(column int) string {
	var name string
	for column > 0 {
		column--
		name = string(rune('A'+column%26)) + name
		column /= 26
	}
	return name
}

func xmlEscape(value string) string {
	var out bytes.Buffer
	_ = xml.EscapeText(&out, []byte(value))
	return out.String()
}

func writeZipFile(writer *zip.Writer, name, body string) error {
	file, err := writer.Create(name)
	if err != nil {
		return err
	}
	_, err = io.WriteString(file, body)
	return err
}

func renderAdminReportPDF(reportType string, sections []adminReportSection) ([]byte, error) {
	lines := []string{adminReportTitle(reportType)}
	for _, section := range sections {
		lines = append(lines, "", section.title, strings.Join(section.columns, " | "))
		for _, row := range section.rows {
			values := make([]string, len(section.columns))
			for i, column := range section.columns {
				values[i] = adminReportValue(row[column])
			}
			lines = append(lines, strings.Join(values, " | "))
		}
	}
	if len(lines) == 1 {
		lines = append(lines, "No data")
	}
	const linesPerPage = 48
	pageCount := (len(lines) + linesPerPage - 1) / linesPerPage
	firstPageObject := 3
	fontObject := firstPageObject + pageCount*2
	objects := make([]string, fontObject+1)
	objects[1] = `<< /Type /Catalog /Pages 2 0 R >>`
	var pageRefs []string
	for page := 0; page < pageCount; page++ {
		pageObject := firstPageObject + page*2
		contentObject := pageObject + 1
		pageRefs = append(pageRefs, fmt.Sprintf("%d 0 R", pageObject))
		pageLines := lines[page*linesPerPage : min((page+1)*linesPerPage, len(lines))]
		stream := pdfTextStream(pageLines)
		objects[pageObject] = fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 %d 0 R >> >> /Contents %d 0 R >>`, fontObject, contentObject)
		objects[contentObject] = fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream)
	}
	objects[2] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(pageRefs, " "), pageCount)
	objects[fontObject] = `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(objects))
	for id := 1; id < len(objects); id++ {
		offsets[id] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", id, objects[id])
	}
	xrefOffset := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects))
	for id := 1; id < len(objects); id++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects), xrefOffset)
	return out.Bytes(), nil
}

func pdfTextStream(lines []string) string {
	var out strings.Builder
	out.WriteString("BT\n/F1 9 Tf\n50 760 Td\n12 TL\n")
	for i, line := range lines {
		if i > 0 {
			out.WriteString("T*\n")
		}
		out.WriteString("(")
		out.WriteString(pdfEscape(line))
		out.WriteString(") Tj\n")
	}
	out.WriteString("ET\n")
	return out.String()
}

func pdfEscape(value string) string {
	var out strings.Builder
	for _, r := range value {
		switch {
		case r == '\\' || r == '(' || r == ')':
			out.WriteByte('\\')
			out.WriteByte(byte(r))
		case r >= 32 && r <= 126:
			out.WriteByte(byte(r))
		case r == '\t':
			out.WriteByte(' ')
		default:
			out.WriteByte('?')
		}
	}
	return out.String()
}

func adminReportValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case time.Time:
		return v.Format(time.RFC3339)
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(value)
	}
}

func adminReportTitle(reportType string) string {
	switch reportType {
	case "revenue":
		return "Revenue Report"
	case "bookings":
		return "Bookings Report"
	case "users":
		return "Users Report"
	default:
		return "Admin Report"
	}
}
