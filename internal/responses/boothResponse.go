package responses

type Status string
const (
    Free     Status = "free"
    Pending  Status = "pending"
    Approved Status = "approved"
)

type BoothResponse struct {
    Id     string `json:"id"`
    Name   string `json:"name"`
    Status Status `json:"status"`
}