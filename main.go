package main

import (
	"hot-coffee/cmd/cli"
	"hot-coffee/internal/configs"
	"hot-coffee/internal/dal"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/router"
	"hot-coffee/internal/service"
	"log"
	"log/slog"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {

	cfg := configs.NewConfigsDB()

	db, err := cfg.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	port := cli.InitFlags()

	menuDal := dal.NewMenuDal(db)
	inventDal := dal.NewInventoryDal(db)
	orderDal := dal.NewOrderDal(db)

	// 3 service implementations
	inventService := service.NewInventoryService(inventDal)
	menuService := service.NewMenuServiceImpl(menuDal)
	orderService := service.NewOrderServiceImpl(orderDal, menuService, inventService)

	// aggregation service implementations
	aggregationService := service.NewAggregationSvc(orderService, menuService)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// 3 handlers
	inventoryHandler := handler.NewInventory(inventService, logger)
	orderHandler := handler.NewOrder(orderService, logger)
	menuHandler := handler.NewMenu(menuService, logger)

	// aggregation handler
	aggregationHandler := handler.NewAggregation(aggregationService, logger)

	mux := router.Router(*menuHandler, *inventoryHandler, *orderHandler, *aggregationHandler)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	logger.Info("starting server", "port", port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
