package main

import "net/http"

import (
	_ "github.com/lipanre/os-cmd/gateway/route"
)

func main() {

	err := http.ListenAndServe("0.0.0.0:8080", nil)

	if err != nil {
		return
	}
}
