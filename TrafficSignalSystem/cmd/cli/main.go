package main

import (
	"time"
	"tss/internal/service"
)

func main() {
	controller := service.NewController(1)
	go func() {
		<-time.After(time.Duration(7) * time.Second)
		controller.CheckEmergencyIntrrupt(4, time.Duration(10)*time.Second)
	}()
	controller.Start()
}
