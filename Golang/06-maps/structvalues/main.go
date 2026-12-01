package main

import "fmt"

type user struct {
	Name string
	City string
	Age  int
}

func main() {
	users := map[int]user{
		101: {Name: "Priya", City: "Chennai", Age: 29},
		102: {Name: "Arjun", City: "Pune", Age: 34},
	}

	// users[101].City = "Mumbai" does not compile:
	// cannot assign to struct field users[101].City in map
	u := users[101]
	u.City = "Mumbai"
	users[101] = u
	fmt.Printf("%+v\n", users[101])

	// a map of string to any can hold mixed values,
	// but you must check the type when you read it back
	settings := map[string]any{"port": 8080, "debug": true, "name": "shorty"}
	if port, ok := settings["port"].(int); ok {
		fmt.Println("port + 1 =", port+1)
	}
	if _, ok := settings["name"].(int); !ok {
		fmt.Println("name is not an int")
	}
}
