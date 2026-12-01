package main

import (
	"example.com/ap1-t03/di"
	"go.uber.org/fx"
)

func main() {
	app := fx.New(di.Module)
	app.Run()
}
