package config

import "os"

var JwtSecret string
var Port string
var ANDROID_CONNECTED_API string

func LoadConfig() {
	JwtSecret = os.Getenv("JWT_SECRET")
	Port = os.Getenv("PORT")
	ANDROID_CONNECTED_API = os.Getenv("ANDROID_CONNECTED_API")
}
