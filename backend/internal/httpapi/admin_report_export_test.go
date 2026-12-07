package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"
)

func TestRenderAdminReportXLSX(t *testing.T) {
	tests := []struct {
		name       string
		reportType string
		data       any
		wantText   []string
	}{
		{
			name:       "revenue",
			reportType: "revenue",
			data: map[string]any{
				"daily":  []map[string]any{{"date": time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), "bookings": int64(2), "revenue": 125.5}},
				"totals": map[string]any{"total_revenue": 125.5, "total_transactions": int64(3)},
			},
			wantText: []string{"Revenue Report", "Daily", "date", "bookings", "revenue", "Totals", "total_revenue", "125.5"},
		},
		{
			name:       "bookings",
			reportType: "bookings",
			data:       map[string]any{"daily": []map[string]any{{"date": "2026-12-01", "bookings": int64(4), "revenue": 80}}},
			wantText:   []string{"Bookings Report", "2026-12-01", "bookings", "80"},
		},
		{
			name:       "users",
			reportType: "users",
			data:       map[string]any{"daily": []map[string]any{{"date": "2026-12-01", "users": int64(5), "verified_users": int64(3)}}},
			wantText:   []string{"Users Report", "verified_users", "3"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			content, contentType, extension, err := renderAdminReport(test.reportType, "excel", test.data)
			if err != nil {
				t.Fatal(err)
			}
			if contentType != adminReportXLSXContentType || extension != "xlsx" {
				t.Fatalf("unexpected metadata: %q, %q", contentType, extension)
			}
			reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
			if err != nil {
				t.Fatalf("output is not a readable zip: %v", err)
			}
			files := map[string]string{}
			for _, file := range reader.File {
				rc, err := file.Open()
				if err != nil {
					t.Fatal(err)
				}
				body, readErr := io.ReadAll(rc)
				closeErr := rc.Close()
				if readErr != nil {
					t.Fatal(readErr)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
				files[file.Name] = string(body)
			}
			for _, name := range []string{"xl/workbook.xml", "xl/worksheets/sheet1.xml"} {
				if _, exists := files[name]; !exists {
					t.Errorf("missing XLSX entry %q", name)
				}
			}
			if err := xml.Unmarshal([]byte(files["xl/worksheets/sheet1.xml"]), new(any)); err != nil {
				t.Fatalf("worksheet XML is invalid: %v", err)
			}
			for _, expected := range test.wantText {
				if !strings.Contains(files["xl/worksheets/sheet1.xml"], expected) {
					t.Errorf("worksheet does not contain %q", expected)
				}
			}
		})
	}
}

func TestRenderAdminReportPDF(t *testing.T) {
	content, contentType, extension, err := renderAdminReport("users", "pdf", map[string]any{
		"daily": []map[string]any{{"date": "2026-12-01", "users": 5}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if contentType != adminReportPDFContentType || extension != "pdf" {
		t.Fatalf("unexpected metadata: %q, %q", contentType, extension)
	}
	if !bytes.HasPrefix(content, []byte("%PDF-1.4")) {
		t.Fatalf("invalid PDF header: %q", content[:min(len(content), 8)])
	}
	if !bytes.Contains(content, []byte("Users Report")) || !bytes.Contains(content, []byte("2026-12-01")) {
		t.Fatal("PDF does not contain the report title and row data")
	}
}

func TestRenderAdminReportRejectsUnsupportedInput(t *testing.T) {
	if _, _, _, err := renderAdminReport("unknown", "pdf", map[string]any{"daily": []any{}}); err == nil {
		t.Fatal("expected unknown report type error")
	}
	if _, _, _, err := renderAdminReport("users", "csv", map[string]any{"daily": []any{}}); err == nil {
		t.Fatal("expected unsupported format error")
	}
}
