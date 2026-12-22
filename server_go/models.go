package main

type Request struct {
	Action   string  `json:"action"`
	Username string  `json:"username"`
	Password string  `json:"password"`
	Name     string  `json:"name"`
	Date     string  `json:"date"`
	Price    float64 `json:"price"`
	Seats    int     `json:"seats"`
	Query    string  `json:"query"`
	EventID  int     `json:"event_id"`
	Category string  `json:"category"`
}

type Response struct {
	Status  string `json:"status"`
	Role    string `json:"role"`
	Message string `json:"message"`
}

type User struct {
	Password string
	Role     string
}