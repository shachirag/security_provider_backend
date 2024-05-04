package main

import "security_provider_backend/app"

// @title Security Provider
// @version 0.0.1
// @description Security Provider Backend (in GoLang)
// @contact.name Chirag Sharma
// @license.name MIT
// @host p99327unip.eu-west-1.awsapprunner.com
func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}

// mmpn2atpcm.eu-west-1.awsapprunner.com
