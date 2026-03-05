package main

import (
	"flag"

	"seoaudit/internal/routes"
	"seoaudit/internal/services"
)

func main() {
	var configFile string

	flag.StringVar(&configFile, "c", "config", "Specify configuration file. Default is config.")
	flag.Parse()

	container := services.NewContainer(configFile)
	routes.NewServer(container)
}
