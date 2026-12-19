package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/FaridMo99/goApiExercise/app/internal/config"
)

func main() {
	envVars, err := config.LoadEnv()

	if err != nil {
		if errors.Is(err, config.ErrEnvVarNotSet) {
			log.Printf("%v",err.Error())
		}
	}

	mux := http.DefaultServeMux


	http.ListenAndServe(":" + envVars.Port, mux)

}