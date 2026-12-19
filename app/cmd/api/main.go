package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/FaridMo99/goApiExercise/app/internal/config"
	"github.com/FaridMo99/goApiExercise/app/internal/handler"
	"github.com/FaridMo99/goApiExercise/app/internal/repo"
)

func main() {

	//config loading
	envVars, err := config.LoadEnv()

	if err != nil {
		if errors.Is(err, config.ErrEnvVarNotSet) {
			log.Printf("%v", err.Error())
		}
	}

	//db connection
	dbCtx := context.Background()
	db := repo.DbClient{
		URL: envVars.DbUrl,
		Ctx: dbCtx,
	}

	dbClient, err := db.Connect()

	if err != nil {
		log.Println(err.Error())
	}
	defer dbClient.Close()

	//http server
	mux := http.DefaultServeMux
	handler.RunApi(mux, dbClient)
	http.ListenAndServe(":"+envVars.Port, mux)

}
