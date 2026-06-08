package service

const DefaultNotificationTemplate = `📢 *{{.Title}}*

👋 Yth. {{.Recipient}},

{{.Message}}

📅 Tanggal : {{.Date}}
⏰ Status  : {{.Status}}

{{if .Footer}}
📝 Catatan : {{.Footer}}
{{end}}

🙏 Terima kasih atas perhatian Anda.
{{if .Organization}}
🏢 {{.Organization}}
{{end}}
`
