package config

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DataBase   *dataBase
	GRPCServer *GRPCServer
	Env        *string
}

type dataBase struct {
	DSN string
}

type GRPCServer struct {
	GRPCServerPort int
	Timeout        time.Duration
}

func Load() (*Config, error) {
	projectRoot, err := filepath.Abs("../..")
	if err != nil {
		log.Println(err)
	}
	envPath := filepath.Join(projectRoot, ".env")

	err = godotenv.Load(envPath)
	if err != nil {
		return nil, err

	}
	serverPort, err := strconv.ParseInt(os.Getenv("SERVER_PORT"), 10, 16)
	if err != nil {
		return nil, err
	}
	envTimeOut := os.Getenv("GRPC_TIMEOUT")
	timeoutGRPC, _ := time.ParseDuration(envTimeOut)
	env := os.Getenv("ENV")
	return &Config{
		DataBase: &dataBase{
			os.Getenv("DSN"),
		},
		GRPCServer: &GRPCServer{
			int(serverPort),
			timeoutGRPC,
		},
		Env: &env,
	}, nil

}
