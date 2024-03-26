package dashboard

type GetAllCounts struct {
	Status  bool           `json:"status"`
	Message string         `json:"message"`
	Data    DashboardCount `json:"data"`
}

type DashboardCount struct {
	
}