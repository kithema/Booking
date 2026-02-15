package main

import (
	"encoding/json"
	"net/http"
	"time"
)

func getAnalytics(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 { 
		weekday = 7
	}
	startOfWeek := now.AddDate(0, 0, 1-weekday).Truncate(24 * time.Hour)
	endOfWeek := startOfWeek.AddDate(0, 0, 7).Add(-time.Second)      

	rows, err := db.Query(
		"SELECT date FROM bookings WHERE user_id = $1 AND date >= $2 AND date <= $3",
		userID,
		startOfWeek.Format("02.01.2006"),
		endOfWeek.Format("02.01.2006"),
	)
	if err != nil {
		http.Error(w, "Ошибка получения данных", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	dayMap := map[string]int{"ПН": 0, "ВТ": 0, "СР": 0, "ЧТ": 0, "ПТ": 0, "СБ": 0, "ВС": 0}
	days := []string{"ПН", "ВТ", "СР", "ЧТ", "ПТ", "СБ", "ВС"}
	dayNames := map[int]string{1: "ПН", 2: "ВТ", 3: "СР", 4: "ЧТ", 5: "ПТ", 6: "СБ", 0: "ВС"}

	total := 0
	for rows.Next() {
		var dateStr string
		rows.Scan(&dateStr)
		t, err := time.Parse("02.01.2006", dateStr)
		if err != nil {
			continue
		}
		day := dayNames[int(t.Weekday())]
		dayMap[day]++
		total++
	}

	maxDay, maxCount := "", 0
	minDay, minCount := "", total
	for _, d := range days {
		if dayMap[d] > maxCount {
			maxCount = dayMap[d]
			maxDay = d
		}
		if dayMap[d] < minCount && dayMap[d] > 0 { 
			minCount = dayMap[d]
			minDay = d
		}
	}

	analytics := Analytics{
		DayCounts: dayMap,
		MaxDay:    maxDay,
		MaxCount:  maxCount,
		MinDay:    minDay,
		MinCount:  minCount,
		Total:     total,
	}

	json.NewEncoder(w).Encode(analytics)
}