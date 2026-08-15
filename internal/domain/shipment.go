package domain

type Contact struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type LineItem struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

type Shipment struct {
	ID          string     `json:"id"`
	Destination string     `json:"destination"`
	Priority    string     `json:"priority"`
	Contact     *Contact   `json:"contact"`
	Items       []LineItem `json:"items"`
}

type Batch struct {
	ID        string     `json:"batch_id"`
	Shipments []Shipment `json:"shipments"`
}
