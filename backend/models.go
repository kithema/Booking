package main

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
}

type Booking struct {
	ID          int    `json:"id"`
	TableNumber string `json:"table_number"`
	Name        string `json:"name"`
	Date        string `json:"date"`  
	Time        string `json:"time"`  
	Phone       string `json:"phone"`
	UserID      int    `json:"user_id,omitempty"`
}

type Analytics struct {
	DayCounts   map[string]int `json:"day_counts"`
	MaxDay      string         `json:"max_day"`
	MaxCount    int            `json:"max_count"`
	MinDay      string         `json:"min_day"`
	MinCount    int            `json:"min_count"`
	Total       int            `json:"total"`
}