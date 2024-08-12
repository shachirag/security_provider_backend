package websocket

func GetAdminUnreadCountsDto(unreadCounts int64) *AdminUnreaCounts {

	unreaCountsObj := AdminUnreaCounts{
		UnreadCounts: unreadCounts,
	}

	return &unreaCountsObj
}

type AdminUnreaCounts struct {
	UnreadCounts int64 `json:"unreadCounts" bson:"unreadCounts"`
}
