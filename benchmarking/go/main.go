package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Record struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	User   string  `json:"user"`
	Active bool    `json:"active"`
	Score  float64 `json:"score"`
}

type Result struct {
	Count        int      `json:"count"`
	AverageScore float64  `json:"average_score"`
	Records      []Record `json:"records"`
}

var data []byte

func init() {
	var err error
	data, err = os.ReadFile("../data.json")
	if err != nil {
		panic(err)
	}
}

func process() ([]byte, error) {
	var records []Record

	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}

	activeRecords := make([]Record, 0)
	var total float64

	for _, record := range records {
		if record.Active {
			activeRecords = append(activeRecords, record)
			total += record.Score
		}
	}

	var average float64

	if len(activeRecords) > 0 {
		average = total / float64(len(activeRecords))
	}

	result := Result{
		Count:        len(activeRecords),
		AverageScore: average,
		Records:      activeRecords,
	}

	return json.Marshal(result)
}

func main() {
	result, err := process()
	if err != nil {
		panic(err)
	}

	fmt.Println(string(result))
}
