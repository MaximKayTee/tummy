//go:build noxlsx

package files

import "errors"

var errNoXLSX = errors.New("xlsx: not in this build")

// Sheets is unavailable in a noxlsx build.
func Sheets(p string) ([]string, error) { return nil, errNoXLSX }

func openXLSX(p, name, sheet string) (Reader, error) { return nil, errNoXLSX }
