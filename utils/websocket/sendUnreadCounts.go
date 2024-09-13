package websocket

func GetAdminUnreadCountsDto(unreadCounts int64, locationUnreadCounts int64) *AdminUnreaCounts {

	unreaCountsObj := AdminUnreaCounts{
		UnreadCounts:         unreadCounts,
		LocationUnreadCounts: locationUnreadCounts,
	}

	return &unreaCountsObj
}

type AdminUnreaCounts struct {
	UnreadCounts         int64 `json:"unreadCounts" bson:"unreadCounts"`
	LocationUnreadCounts int64 `json:"locationUnreadCounts" bson:"locationUnreadCounts"`
}
