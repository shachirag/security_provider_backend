package commonApis

type DressCodesResDto struct {
	Status  bool         `json:"status"`
	Message string       `json:"message"`
	Data    []DressCodes `json:"data"`
}

type DressCodes struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}
