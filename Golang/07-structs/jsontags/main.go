package main

import (
	"encoding/json"
	"fmt"
)

type user struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"`
	password string // lowercase: not exported, json can't see it
}

func main() {
	u := user{ID: 7, Name: "Ravi", password: "hunter2"}
	b, err := json.Marshal(u)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))

	var back user
	err = json.Unmarshal([]byte(`{"id":8,"name":"Meera","email":"meera@example.com"}`), &back)
	fmt.Printf("%+v %v\n", back, err)
}
