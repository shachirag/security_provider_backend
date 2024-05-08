package websockets

type CountResDto struct {
	Status   bool     `json:"status"`
	Message  string   `json:"message"`
	CountRes CountRes `json:"data"`
}

type CountRes struct {
	AdminTotalUnreadCount          int32 `json:"adminTotalUnreadCount"`
	AdminTotalUnreadLocationsCount int32 `json:"adminTotalUnreadLocationsCount"`
}
