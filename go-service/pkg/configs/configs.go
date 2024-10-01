package configs

import (
	"go-service/pkg/logger"

	"gopkg.in/ini.v1"
)

const iniFileName = "config.ini"

func InitConfig() *ini.File {
	cfg, err := ini.Load(iniFileName)
	if err != nil {
		logger.Error("Failed to load config file: " + err.Error())
		cfg = ini.Empty()
	}
	return cfg
}
func CheckConfigUserVals() bool {
	cfg := InitConfig()
	usernameKey := cfg.Section("").HasKey("username")
	passwordKey := cfg.Section("").HasKey("password")

	return usernameKey && passwordKey
}

func CheckConfigServerVal() bool {
	cfg := InitConfig()
	return cfg.Section("").HasKey("address")
}

func CheckConfigServiceName() bool {
	cfg := InitConfig()
	return cfg.Section("").HasKey("service_name")
}

func SaveUserVals(username string, password string) {
	cfg := InitConfig()
	cfg.Section("").NewKey("username", username)
	cfg.Section("").NewKey("password", password) //TODO: use hash
	cfg.SaveTo(iniFileName)

	logger.Verbose("Updated config file")
}

func SaveServerVal(address string) {
	cfg := InitConfig()
	cfg.Section("").NewKey("address", address)
	cfg.SaveTo(iniFileName)
	logger.Verbose("Updated config file")
}

func SaveServiceName(service_name string) {
	cfg := InitConfig()
	cfg.Section("").NewKey("service_name", service_name)
	cfg.SaveTo(iniFileName)
	logger.Verbose("Updated config file")
}

func GetAllConfigVals() (string, string, string, string, string) {
	cfg := InitConfig()
	address := cfg.Section("").Key("address").String()
	serviceName := cfg.Section("").Key("service_name").String()
	username := cfg.Section("").Key("username").String()
	password := cfg.Section("").Key("password").String()
	connectionCode := cfg.Section("").Key("connection_code").String()
	return address, serviceName, username, password, connectionCode
}

func SaveConnectionCode(connectionCode string) {
	cfg := InitConfig()
	cfg.Section("").NewKey("connection_code", connectionCode)
	cfg.SaveTo(iniFileName)
	logger.Verbose("Updated config file")
}
