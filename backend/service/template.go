package service

const DefaultMessageTemplate = `Halo {{if .Recipient}}{{.Recipient}}{{else}}Bapak/Ibu{{end}},

{{.Message}}{{if .ActionText}}

{{.ActionText}}{{end}}{{if .ActionURL}}
{{.ActionURL}}{{end}}{{if .Date}}

Jadwal: {{.Date}}{{end}}{{if .Status}}
Status: {{.Status}}{{end}}{{if .Footer}}

{{.Footer}}{{end}}

Terima kasih{{if .Organization}},
{{.Organization}}{{else}}.{{end}}
`

// DefaultNotificationTemplate dipertahankan agar kode lama tetap kompatibel.
// Formatnya sudah dibuat lebih natural seperti chat biasa, bukan format surat atau broadcast berlebihan.
const DefaultNotificationTemplate = DefaultMessageTemplate
