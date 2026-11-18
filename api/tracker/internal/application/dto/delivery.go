package dto

type Delivery struct {
	UserID       string           `json:"user_id"`
	Notification NotificationView `json:"notification"`
}
