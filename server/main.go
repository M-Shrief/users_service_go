package main

import (
	"users_service_go/server/cache"
	"users_service_go/server/config"
	"users_service_go/server/database"
	"users_service_go/server/internal/logger"
	"users_service_go/server/router"
)

func main() {
	// Load Config Variables
	config.LoadENV()

	// Init Logger
	logger.Init()

	_, err := database.NewDatabase()
	if err != nil {
		logger.Error().Err(err).Msg("Couldn't initialize db connection")
	}
	// Create DB Enums
	database.CreateEnumsIfNotExists()
	// Auto Migrate Models (Optional)
	database.Migrate()

	// Initiate cache client
	cache_client, err := cache.NewCache()
	if err != nil {
		logger.Error().Err(err).Msg("Couldn't initialize cache connection")
	}
	defer cache_client.Close()

	// Initiate the router and listen for requests
	router.Init()
}
