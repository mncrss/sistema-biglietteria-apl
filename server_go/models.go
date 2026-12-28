package main

type Request struct {
	Action   string  `json:"action"`
	Username string  `json:"username"`
	Password string  `json:"password"`
	Name     string  `json:"name"`
	Location string  `json:"location"`
	Date     string  `json:"date"`
	Price    float64 `json:"price"`
	Seats    int     `json:"seats"`
	Query    string  `json:"query"`
	EventID  int     `json:"event_id"`
	Category string  `json:"category"`
}

type Response struct {
	Status  string `json:"status"`
	Role    string `json:"role,omitempty"`
	Message string `json:"message,omitempty"`
	EventID int64   `json:"event_id,omitempty"`
	Events  []Event `json:"events,omitempty"`
	TicketCode string  `json:"ticket_code,omitempty"`
	FinalPrice float64 `json:"final_price,omitempty"`
	Report  []ReportItem `json:"report,omitempty"`
}

type Event struct {
	EventID        int     `json:"event_id"`
	Name           string  `json:"name"`
	Location       string  `json:"location"`
	Date           string  `json:"date"`
	Price          float64 `json:"price"`
	SeatsAvailable int     `json:"seats_available"`
	SeatsSold      int     `json:"seats_sold"`
}

type ReportItem struct {
	Name    string  `json:"name"`
	Sold    int     `json:"sold"`
	Revenue float64 `json:"revenue"`
}

type User struct {
	Password string
	Role     string
}