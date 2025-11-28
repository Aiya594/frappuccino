package main

import (
	"hot-coffee/cmd/cli"
	config "hot-coffee/internal/configs"
	"hot-coffee/internal/dal"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/router"
	"hot-coffee/internal/service"
	"hot-coffee/internal/storage"
	"log"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	cfg := config.NewConfigsDB()

	db, err := storage.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	port := cli.InitFlags()

	menuDal := dal.NewMenuDal(db)
	inventDal := dal.NewInventoryDal(db)
	orderDal := dal.NewOrderDal(db, menuDal)

	reportDal := dal.NewReportDal(db)

	// 3 service implementations
	inventService := service.NewInventoryService(inventDal)
	menuService := service.NewMenuServiceImpl(menuDal)
	orderService := service.NewOrderServiceImpl(orderDal, menuService, inventService)

	// report service implementations
	reportService := service.NewReportSvc(reportDal, orderService, menuService)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// 3 handlers
	inventoryHandler := handler.NewInventory(inventService, logger)
	orderHandler := handler.NewOrder(orderService, logger)
	menuHandler := handler.NewMenu(menuService, logger)

	// aggregation handler
	aggregationHandler := handler.NewReport(reportService, logger)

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
