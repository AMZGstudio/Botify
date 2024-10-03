package main

import (
	network "go-service/internal/network"
	userinteraction "go-service/internal/user_interaction"
	configs "go-service/pkg/configs"
	logger "go-service/pkg/logger"
)

func main() {
	logger.Info("Botify service has started")

	if !configs.CheckConfigServerVal() {
		address := userinteraction.GetServerVal()
		configs.SaveServerVal(address)
	}

	if !configs.CheckConfigServiceName() {
		name := userinteraction.GetServiceName(false)
		configs.SaveServiceName(name)
	}

	if !configs.CheckConfigUserVals() {
		user, pass := userinteraction.GetUserVals()
		configs.SaveUserVals(user, pass)
	}

	go network.Conn.StartNetworking(configs.GetAllConfigVals())
	go userinteraction.ListenForCommands()

	select {}
}
