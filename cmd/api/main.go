package main

import (
	"github.com/wellalencarweb/challenge-rate-limiter/config"
	"github.com/wellalencarweb/challenge-rate-limiter/internal/pkg/dependencyinjector"
)

func main() {
	configs, err := config.Load(".")
	if err != nil {
		panic(err)
	}

	di := dependencyinjector.NewDependencyInjector(configs)

	deps, err := di.Inject()
	if err != nil {
		panic(err)
	}

	deps.WebServer.Start()
}
