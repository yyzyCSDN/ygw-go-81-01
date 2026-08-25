package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"bwt/internal/filter"
	"bwt/internal/flow"
	"bwt/internal/lock"
	"bwt/internal/model"
	"bwt/internal/process"
	"bwt/internal/record"
	"bwt/internal/uv"
	"bwt/internal/valve"
)

type nopConfirmer struct{}

func (nopConfirmer) Confirm(id model.ValveID, want model.ValvePosition) error {
	return nil
}

func main() {
	config := DefaultConfig()
	flag.StringVar(&config.Addr, "addr", config.Addr, "listen address")
	flag.StringVar(&config.DataDir, "dir", config.DataDir, "data directory")
	flag.StringVar(&config.WebDir, "web", config.WebDir, "web asset directory")
	flag.Parse()

	if err := os.MkdirAll(config.DataDir, 0755); err != nil {
		log.Fatal(err)
	}

	filterUnit := filter.NewUnit(2.5)
	uvUnit := uv.NewUnit()
	meter := flow.NewMeter(180)
	meter.BindFilterProbe(filterUnit.IsClogged)
	filterUnit.AddBackwashListener(func() error {
		meter.InvalidateFilterState()
		return nil
	})

	valves := valve.NewController(8*time.Second, nopConfirmer{})
	valves.Register("discharge-main")

	store := process.NewTankStore()
	interlock := lock.NewInterlock(nil, meter, 8*time.Second)
	journal := record.NewJournal(config.DataDir)

	service := process.NewService(process.Options{
		Filter: filterUnit,
		UV:     uvUnit,
		Flow:   meter,
		Valves: valves,
		Lock:   interlock,
		Record: journal,
		Store:  store,
	})

	server := NewServer(service, config)
	log.Printf("ballast water treatment service listening on %s", config.Addr)
	if err := http.ListenAndServe(config.Addr, server); err != nil {
		log.Fatal(err)
	}
}
