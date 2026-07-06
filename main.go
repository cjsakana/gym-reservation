package main

import (
	"grs/build"
	"grs/flag"
	"grs/initialize"
	"grs/svc"
)

func main() {
	svc.Config = initialize.InitConf()
	svc.Log = initialize.InitLogger()
	initialize.OtherInit()
	svc.DB = initialize.InitGorm()
	svc.Redis = initialize.ConnectRedis()
	defer svc.Redis.Close()

	flag.InitFlag()
	initialize.InitCron()

	build.RunServer()
}
