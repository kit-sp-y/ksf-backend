package responses

type ProductTypePercentResponse struct {
	ProductType string `json:"product_type"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
	Percent float64 `json:"percent"`
}

type FacultyPercentResponse struct {
	Faculty string  `json:"faculty"`
	Name    string  `json:"name"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

type YearAmountResponse struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}
type DashboardDataResponse struct {
	TotalStores      int `json:"total_stores"`
	TotalCancelled   int `json:"total_cancelled"`
	TotalOutOfTime   int `json:"total_out_of_time"`
}
