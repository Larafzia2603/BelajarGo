package main

import (
	"encoding/json"
	"fmt"
)

type Mahasiswa struct {
	Id     int    `json:"id"`
	Name   string `json:"name"`
	Nim    string `json:"nim"`
	Gender string `json:"gender"`
}

func decode(jsonStr string, m *Mahasiswa) error {
	return json.Unmarshal([]byte(jsonStr), m)
}

func encode(mahasiswa []Mahasiswa) ([]byte, error) {
	return json.Marshal(mahasiswa)
}

func main() {
	jsonData := `{
		"id": 1,
		"name": "Abdul",
		"nim": "121212",
		"gender": "male"
	}`

	var m Mahasiswa
	if err := decode(jsonData, &m); err != nil {
		fmt.Println("Error decode:", err)
		return
	}
	fmt.Println("Hasil decode:", m)

	newmahasiswa := []Mahasiswa{
		{Id: 2, Name: "Siti", Nim: "180182", Gender: "female"},
		{Id: 3, Name: "Latifah", Nim: "160102", Gender: "female"},
		{Id: 4, Name: "Budi", Nim: "1120272", Gender: "male"},
		{Id: 5, Name: "Anugrah", Nim: "260326", Gender: "male"},
		{Id: 6, Name: "Fauzia", Nim: "030616", Gender: "female"},
	}

	jsonBytes, err := encode(newmahasiswa)
	if err != nil {
		fmt.Println("Error encode:", err)
		return
	}

	fmt.Println("Hasil encode semua mahasiswa:", string(jsonBytes))
}
