package commonApis

type BusinessesResDto struct {
	Status  bool         `json:"status"`
	Message string       `json:"message"`
	Data    []Businesses `json:"data"`
}

type Businesses struct {
	Name          string  `json:"name"`
	// Price         float64 `json:"price"`
	SecurityLevel string  `json:"securityLevel" bson:"securityLevel"`
}
