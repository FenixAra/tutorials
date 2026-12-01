package dtos_test

import (
	"encoding/json"
	"fmt"

	"example.com/shop/internal/dtos"
	"example.com/shop/internal/models"
)

// What a client would see if we sent the GORM model as it is,
// next to the DTO we really send.
func Example_modelVsDTO() {
	p := models.Product{Name: "Masala chai", PricePaise: 4900}
	p.ID = 1

	raw, _ := json.Marshal(p)
	fmt.Println("model:", string(raw))

	dto, _ := json.Marshal(dtos.FromModel(p))
	fmt.Println("dto:", string(dto))
	// Output:
	// model: {"ID":1,"CreatedAt":"0001-01-01T00:00:00Z","UpdatedAt":"0001-01-01T00:00:00Z","DeletedAt":null,"Name":"Masala chai","PricePaise":4900}
	// dto: {"id":1,"name":"Masala chai","price_paise":4900}
}
