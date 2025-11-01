package main

import (
	"fmt"
	"os"
	"rfx/api"
	"rfx/cache"
	"rfx/database"
	"rfx/log"
	"runtime"
	"time"

	cgw "rfx/cache/gateway"
	databasegw "rfx/database/gateway"
	"rfx/database/mediabase"
	mbgw "rfx/database/mediabase/gateway"
	hookgw "rfx/log/hook/gateway"
	"rfx/notification/email"
	emailgw "rfx/notification/email/gateway"
	"github.com/spf13/viper"
)

var (
	serviceLogger log.SLoger
	databaseIf    database.Interface
	emailIf       email.Interface
	mediabaseIf   mediabase.Interface
	cacheIf       cache.Interface
)

// os.Getenv("SENDGRID_API_KEY")
func init() {
	// Load environment variables from .env file
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Warning: Could not load .env file: %v\n", err)
	}

	// Init Service Logs
	serviceLogger = log.InitServiceLoger("info")
	hk, err := hookgw.ConnectHook(
		hookgw.HOOKTYPE("amazonKinesis"), map[string]string{
			"accesskey": "",
			"secretkey": "",
			"region":    "",
		})

	if err != nil {
		serviceLogger.Log.Errorln(err)
	} else {
		hook := hk.GetHookOrigin()
		serviceLogger.Log.Hooks.Add(hook)
	}

	// Init Database
	databaseIf, err = databasegw.DBConnect(databasegw.DBTYPE("mongodb"), map[string]string{
		// "url":      "mongodb://mongodb.railway.internal",
		"url":      "mongodb://mongo:IjYRTLrFCsfVQDkFHPRKDCWUQQFnKNTf@monorail.proxy.rlwy.net:34387",
		"username": "mongo",
		"password": "IjYRTLrFCsfVQDkFHPRKDCWUQQFnKNTf",
	})
	if err != nil {
		serviceLogger.Log.Errorln(err)
	}

	// Init Email
	emailIf = emailgw.EConnect(emailgw.ETYPE("mailgun"), map[string]string{
		"API_KEY":      viper.GetString("MAILGUN_API_KEY"),
		"SENDER_NAME":  viper.GetString("SENDER_NAME"),
		"SENDER_EMAIL": viper.GetString("SENDER_EMAIL"),
		"DOMAIN":       viper.GetString("DOMAIN"),
	})

	// Init Mediabase
	mediabaseIf, err = mbgw.ConnectMediabase(mbgw.TYPE("cloudinary"), map[string]string{
		"CLOUD_NAME": "dhhlxzafw",
		"API_KEY":    "224731565375592",
		"API_SECRET": "IQbk2kKAxcpl-HgBsbP-rcYr-rY",
	})
	if err != nil {
		serviceLogger.Log.Errorln(err)
	}

	// Init Cache
	cacheIf = cgw.ConnectCache(cgw.CACHETYPE("ristretto"))
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("rfx panic: ", r)
			time.Sleep(1 * time.Second)
		}
	}()

	// TODO:
	// USE: 512GB Ram = 125,000 Max Goroutines
	// 1GB Ram = 250,000 Max Goroutines
	// 2GB Ram = 500,000 Max Goroutines

	go func() {
		for {
			time.Sleep(5 * time.Minute)
			if runtime.NumGoroutine() < 100 {
				serviceLogger.Log.Infoln(runtime.NumGoroutine())
				continue
			} else {
				serviceLogger.Log.Warningln(runtime.NumGoroutine())
			}
		}
	}()

	secret := os.Getenv("SECRET")
	// If SECRET is not set, assign an empty string
	if secret == "" {
		secret = "rfxv0.1"
	}

	port := os.Getenv("PORT")
	// If SECRET is not set, assign an empty string
	if port == "" {
		port = "9090"
	}

	//RESTful API start
	serviceLogger.Log.Panic(api.Start(
		secret,
		port,
		databaseIf,
		cacheIf,
		emailIf,
		mediabaseIf,
		serviceLogger,
	))
}
