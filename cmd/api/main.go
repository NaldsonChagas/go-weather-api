package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/naldsonChagas/go-hex-api/docs"
	cityhttp "github.com/naldsonChagas/go-hex-api/internal/adapters/in/http"
	"github.com/naldsonChagas/go-hex-api/internal/adapters/out/weather"
	"github.com/naldsonChagas/go-hex-api/internal/application"
	"github.com/naldsonChagas/go-hex-api/internal/database"
	"github.com/naldsonChagas/go-hex-api/internal/repositories/postgres"
)

// @title Go Hex API
// @version 1.0
// @description City management API with weather validation via Open-Meteo
// @host localhost:8080
// @BasePath /

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using existing environment variables")
	}

	conn, err := database.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("error connecting to database: ", err)
	}
	defer conn.Close(context.Background())

	weatherClient := weather.NewOpenMeteoClient(os.Getenv("OPEN_METEO_BASE_URL"))

	cityRepo := postgres.NewCityRepository(conn)

	cityUseCase := application.NewCityUseCase(cityRepo, weatherClient)

	cityHandler := cityhttp.NewCityHandler(cityUseCase)

	router := cityhttp.NewRouter(cityHandler)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("server starting on :" + port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("server failed: ", err)
	}
}