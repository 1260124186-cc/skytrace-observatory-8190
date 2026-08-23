package main

import (
	"log"
	"net/http"
	"os"

	"example.com/skytrace-observatory/internal/api"
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
)

func main() {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("andromeda", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
	runs := execution.NewService(plans)
	server := api.NewServer(targets, profiles, plans, runs)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("skytrace listening on :%s", port)
	if err := http.ListenAndServe(":"+port, server.Routes()); err != nil {
		log.Fatal(err)
	}
}
