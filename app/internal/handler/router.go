package handler

import (
	"database/sql"
	"net/http"

	"github.com/FaridMo99/goApiExercise/app/internal/repo"
	"github.com/FaridMo99/goApiExercise/app/internal/service"
)

func initApi(dbClient *sql.DB) (*CarHandler, *UserHandler, *UserCarHandler) {
	carRepo := repo.NewCarRepository(dbClient)
	userRepo := repo.NewUserRepository(dbClient)
	userCarRepo := *repo.NewUserCarRepository(dbClient)

	carService := service.NewCarService(carRepo)
	userService := service.NewUserService(userRepo)
	userCarService := service.NewUserCarService(userCarRepo)

	carHandler := NewCarHandler(carService)
	userHandler := NewUserHandler(userService)
	userCarHandler := NewUserCarHandler(userCarService)

	return carHandler, userHandler, userCarHandler
}

func startCarRoutes(mux *http.ServeMux, carH *CarHandler) {

	mux.HandleFunc("GET /", carH.GetAll)

	mux.HandleFunc("GET /cars", carH.GetAll)
	mux.HandleFunc("POST /cars", carH.Create)

	mux.HandleFunc("GET /cars/{carId}", carH.GetByID)
	mux.HandleFunc("PATCH /cars/{carId}", carH.Update)
	mux.HandleFunc("DELETE /cars/{carId}", carH.Delete)

}

func startUserRoutes(mux *http.ServeMux, userH *UserHandler) {

	mux.HandleFunc("GET /users", userH.GetAll)
	mux.HandleFunc("POST /users", userH.Create)

	mux.HandleFunc("GET /users/{userId}", userH.GetByID)
	mux.HandleFunc("DELETE /users/{userId}", userH.Delete)
	mux.HandleFunc("PATCH /users/{userId}", userH.Update)

}

func startUserCarRoutes(mux *http.ServeMux, userCarH *UserCarHandler) {

	mux.HandleFunc("GET /users/{userId}/cars", userCarH.GetAllCars)
	mux.HandleFunc("POST /users/{userId}/cars", userCarH.CreateCar)

	mux.HandleFunc("GET /users/{userId}/cars/{carId}", userCarH.GetCarByUserIdandCarId)
	mux.HandleFunc("DELETE /users/{userId}/cars/{carId}", userCarH.DeleteCar)
	mux.HandleFunc("PATCH /users/{userId}/cars/{carId}", userCarH.UpdateCar)

}

func RunApi(mux *http.ServeMux, dbClient *sql.DB) {
	carH, userH, userCarH := initApi(dbClient)

	startCarRoutes(mux, carH)
	startUserRoutes(mux, userH)
	startUserCarRoutes(mux, userCarH)
}
