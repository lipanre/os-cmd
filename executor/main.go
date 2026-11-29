package main

import (
	"fmt"
	"runtime"

	"github.com/lipanre/os-cmd/common/command"
	"github.com/lipanre/os-cmd/executor/common"
)

func main() {

	os := runtime.GOOS
	fmt.Printf("current os info: %s is running on %s\n", os, runtime.GOARCH)

	executor, ok := ResolveExecutor(common.WINDOWS)
	if !ok {
		_ = fmt.Errorf("cannot find executor for %s", runtime.GOOS)
		runtime.Goexit()
	}
	executor.Execute(&command.ShutDownCommand{DelayTime: 10, Force: false})
}
