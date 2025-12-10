package main

import (
	"WsgSpider/datadrive"
	"fmt"

	log "github.com/cihub/seelog"
	"github.com/urfave/cli"

	//	"gwzSpider/repositories"
	"WsgSpider/service"
	"WsgSpider/web"
	"os"
	//"github.com/kataras/iris"
)

var (
	Conf datadrive.MainConfig
)

func main() {
	version := "1.0"
	name := "GWZ"
	configDir := datadrive.GetExecutePath()
	appcli := cli.NewApp()
	appcli.Name = "GWZ"
	appcli.Version = "1.0.0"
	appcli.Flags = []cli.Flag{
		cli.StringFlag{
			Name:        "config,c",
			Value:       ".",
			Usage:       "is config dir",
			Destination: &configDir,
		},
	}
	appcli.Action = func(c *cli.Context) error {
		fmt.Println("start Spider " + name + version)
		return nil
	}
	// 接受os.Args启动程序
	appcli.Run(os.Args)
	//获取主要配置 Conf
	//fmt.Println("configDir" + configDir)
	//fmt.Println("configDir+config.toml" + configDir + "/config.toml")
	Conf, err := datadrive.GetMainConfig(configDir + "/config.toml")
	if err != nil {
		panic(err)
	}
	fmt.Printf("conf:%v", Conf)
	//////////start log
	logger, err := log.LoggerFromConfigAsFile(configDir + "/" + Conf.LogConfig)
	if err != nil {
		//fmt.Println("parse datadrive.xml error")
		log.Error("载入 log.xml 失败")
		panic(log.Error(err))
		os.Exit(2)
	}
	//替换记录器
	log.ReplaceLogger(logger)
	defer log.Flush()
	//////////end log
	//log转入Service以内 以便后续获取
	service.Conf = Conf
	//Redis 配置传入 datadrice
	datadrive.Redis = Conf.Redis
	//Rules 生成在service内
	service.RuleGenerate(configDir, Conf.RuleDir)
	//Mgo 配置传入 datadrice
	datadrive.MgoDb_link(service.Conf.Mongodb.DbUrl, service.Conf.Mongodb.DbUser, service.Conf.Mongodb.DbPass, service.Conf.Mongodb.DbName, 1024)
	datadrive.MongoDbName = service.Conf.Mongodb.DbName
	datadrive.MainDir = configDir
	datadrive.IndexAutoWork(service.Conf.Redisearch)
	err=datadrive.InitFileCheck(datadrive.MainDir)
	if err!=nil{
		panic(err)
	}
	//遍历输出规则
	//for _,i:=range datadrive.HandleRuleTomlStructToSlice(service.RuleSet["ziyouge"]){
	//	fmt.Println(i)
	//}
	//用线程启动采集服务
	service.Spider.Switch = service.Conf.SpiderAuto
	go service.SpiderRun(service.Conf.SpiderRun)
	//启动web服务
	web.WebRun(configDir)
}
