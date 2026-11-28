package main

import (
	"context"

	"transaction_service/internal/observability"
	_ "transaction_service/routers"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/filter/cors"
	"github.com/go-sql-driver/mysql"
)

func main() {
	observability.Install(beego.BConfig, beego.BeeApp.Handlers)
	sqlConn, err := beego.AppConfig.String("sqlconn")
	if err != nil {
		observability.Logger(context.Background()).Error("database_config_failed")
	}
	_ = mysql.SetLogger(observability.DatabaseLogger{})
	if err := orm.RegisterDataBase("default", "mysql", sqlConn); err != nil {
		observability.Logger(context.Background()).Error("database_registration_failed")
	}

	beego.InsertFilter("*", beego.BeforeRouter, cors.Allow(&cors.Options{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:8000", "http://13.40.60.131", "http://13.40.60.131:8001", "http://167.86.115.44:8002", "makufoodsltd.com", "makufoodsltd.net", "https://makufoodsltd.net", "https://www.makufoodsltd.net", "https://www.makufoodsltd.com", "https://makufoodsltd.com", "https://admin.bridgeafrica.group"},
		AllowMethods:     []string{"PUT", "PATCH", "POST", "GET", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	if beego.BConfig.RunMode == "dev" {
		beego.BConfig.WebConfig.DirectoryIndex = true
		beego.BConfig.WebConfig.StaticDir["/swagger"] = "swagger"
	}
	orm.Debug = false

	beego.Run()
}
