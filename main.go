package main

import (
	"linkedin-bot/cmd"
	"linkedin-bot/config"
	"linkedin-bot/logger"
	"log"
	"os"
)

func main() {
	env, err := config.Load()
	if err != nil {
		log.Fatal("couldn't load config env", err)
	}

	logr, err := logger.NewLogger(env)
	if err != nil {
		log.Fatal("error setting up logger", err)
	}

	if err := cmd.TviewCli(env, logr); err != nil {
		os.Exit(1)
	}
}
