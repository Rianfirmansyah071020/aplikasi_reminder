// service/notification_interface.go
package service

type SendResult struct {
	StatusCode   int
	ResponseBody string
}

type NotificationClient interface {
	SendMessage(target string, message string, name string) (SendResult, error)
}
