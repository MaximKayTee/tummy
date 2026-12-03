//go:build !noxlsx

package files

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Sheets lists the sheets of an xlsx file in workbook order.
func Sheets(p string) ([]string, error) {
	f, err := excelize.OpenFile(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.GetSheetList(), nil
}

type xlsxReader struct {
	f      *excelize.File
	rows   *excelize.Rows
	name   string
	header []string
	n      int
}

func openXLSX(p, name, sheet string) (*xlsxReader, error) {
	f, err := excelize.OpenFile(p, excelize.Options{ShortDatePattern: "yyyy-mm-dd", LongDatePattern: "yyyy-mm-dd"})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	list := f.GetSheetList()
	if sheet == "" && len(list) > 0 {
		sheet = list[0]
	}
	found := false
	for _, s := range list {
		found = found || s == sheet
	}
	if !found {
		f.Close()
		return nil, fmt.Errorf("%s: no sheet %q (%s)", name, sheet, strings.Join(list, ", "))
	}
	rows, err := f.Rows(sheet)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	x := &xlsxReader{f: f, rows: rows, name: name, header: []string{}}
	h, _, err := x.Next()
	if err != nil {
		x.Close()
		return nil, err
	}
	if h != nil {
		x.header = Names(h)
	}
	return x, nil
}

func (x *xlsxReader) Header() []string { return x.header }

func (x *xlsxReader) Next() ([]string, int, error) {
	if !x.rows.Next() {
		if err := x.rows.Error(); err != nil {
			return nil, 0, fmt.Errorf("%s: %w", x.name, err)
		}
		return nil, 0, nil
	}
	x.n++
	cells, err := x.rows.Columns()
	if err != nil {
		return nil, x.n, fmt.Errorf("%s: row %d: %w", x.name, x.n, err)
	}
	if cells == nil {
		cells = []string{}
	}
	return cells, x.n, nil
}

func (x *xlsxReader) Close() error {
	x.rows.Close()
	return x.f.Close()
}
