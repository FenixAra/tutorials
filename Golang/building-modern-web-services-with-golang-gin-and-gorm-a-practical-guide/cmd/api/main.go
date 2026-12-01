// Command api runs the shop HTTP service.
package main

import (
	"log"

	"example.com/shop/internal/config"
	"example.com/shop/internal/daos"
	"example.com/shop/internal/database"
	"example.com/shop/internal/handlers"
	"example.com/shop/internal/routes"
	"example.com/shop/internal/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}

	// Wire the layers: DAO -> service -> handler -> router.
	dao := daos.NewProductDAO(db)
	svc := services.NewProductService(dao)
	h := handlers.NewProductHandler(svc)
	r := routes.New(h)

	log.Printf("listening on %s (db: %s)", cfg.Addr, cfg.DBPath)
	if err := r.Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
