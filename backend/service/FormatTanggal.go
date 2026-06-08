package service

import "time"

func FormatTanggal(t time.Time) string {
	return t.Format("02-01-06") // dd-mm-yy
}
