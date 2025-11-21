package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"hot-coffee/cmd/cli"
	"hot-coffee/internal/dal"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/router"
	"hot-coffee/internal/service"
)

func main() {
	dir, port := cli.InitFlags()

	// 3 data layer implementations
	menuDal := dal.NewMenuDal(dir)
	inventDal := dal.NewInventoryDal(dir)
	orderDal := dal.NewOrderDal(dir)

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

	logger.Info("starting server", "port", port, "directory", dir)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
