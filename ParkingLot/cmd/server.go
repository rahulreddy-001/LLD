package cmd

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"plot/internal/entity"
	"plot/internal/repository"
	"plot/internal/router"
	"plot/internal/service"
	"syscall"
)

func RunHTTPServer() {
	db, err := getDB()
	if err != nil {
		log.Panicf("failed connecting to db with error, %s\n", err)
	}
	// auto create tables

	err = db.Migrator().AutoMigrate(
		&entity.Pricing{},
		&entity.Payment{},
		&entity.Ticket{},
		&entity.Receipt{},
		&entity.Slot{},
	)
	if err != nil {
		log.Panicf("failed migrating tables with error, %s\n", err)
	}
	repository := repository.NewRepository(db)
	services := service.CreateServices(repository)
	router := router.NewRouter(services, repository)

	server := http.Server{
		Addr:    "0.0.0.0:8088",
		Handler: router,
	}

	go func() {
		log.Println("listening on port :8088")
		server.ListenAndServe()
		log.Println("stopped listening on port :8088")
	}()
	// graceful shutdown
	waitSIGINT()
	log.Println("stopping service")
	server.Close()
	log.Println("stopped service")
}

func waitSIGINT() {
	var c chan os.Signal = make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGABRT)
	<-c
	signal.Stop(c)
	close(c)
	for range c {
	}
}
