package main

import (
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
	// 2. Create DB Enums
	database.CreateEnumsIfNotExists()
	// 3. Auto Migrate Models (Optional)
	database.Migrate()

	// Initiate the router and listen for requests
	router.Init()
}
