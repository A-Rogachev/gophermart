package main

import (
	"errors"
	"flag"
	"os"
)

const (
	DefaultServerAddress = ":8080"
	DefaultLogLevel      = "info"
	DefaultDBDriverName  = "pgx"
)

type ServerConfig struct {
	ServerAddress string `env:"RUN_ADDRESS"`
	LogLevel      string
	DBconfig      DBConfig
	AccrualSysCfg AccrualServiceConfig
}

type DBConfig struct {
	DriverName string
	DSN        string `env:"DATABASE_URI"`
}

type AccrualServiceConfig struct {
	Address string `env:"ACCRUAL_SYSTEM_ADDRESS"`
}

func LoadConfig() (ServerConfig, error) {
	var cfg ServerConfig

	// чтение из переменных среды
	accrualAddr, ok := os.LookupEnv("ACCRUAL_SYSTEM_ADDRESS")
	if ok && accrualAddr != "" {
		cfg.AccrualSysCfg.Address = accrualAddr
	}

	serverAddr, ok := os.LookupEnv("RUN_ADDRESS")
	if ok && serverAddr != "" {
		cfg.ServerAddress = serverAddr
	}

	dbURI, ok := os.LookupEnv("DATABASE_URI")
	if ok && dbURI != "" {
		cfg.DBconfig.DSN = dbURI
	}

	// парсинг флагов
	flag.StringVar(&cfg.ServerAddress, "a", DefaultServerAddress, "address and port to run server")
	flag.StringVar(&cfg.LogLevel, "log-level", DefaultLogLevel, "log level")

	flag.StringVar(&cfg.DBconfig.DSN, "d", "", "database connection settings")
	flag.StringVar(&cfg.DBconfig.DriverName, "dn", DefaultDBDriverName, "driver name")

	flag.StringVar(&cfg.AccrualSysCfg.Address, "r", "", "accrual system address")

	flag.Parse()

	// ранний выход если адрес системы начисления баллов не передан пользователем
	if cfg.AccrualSysCfg.Address == "" {
		return cfg, errors.New("accrual system address not provided")
	}
	// ранний выход если адрес для подключения к БД не передан пользователем
	if cfg.DBconfig.DSN == "" {
		return cfg, errors.New("db connection address not provided")
	}

	return cfg, nil
}
