package main

import (
	"fmt"

	"github.com/lipanre/os-cmd/common/command"
	"github.com/lipanre/os-cmd/executor/common"
)

var executorRegistry = map[common.Platform]command.Executor{}

func init() {
	executorRegistry[common.WINDOWS] = WindowsCommandExecutor{}
}

func ResolveExecutor(platform common.Platform) (e command.Executor, ok bool) {
	e, ok = executorRegistry[platform]
	return
}

type WindowsCommandExecutor struct {
}

func (executor WindowsCommandExecutor) Execute(command command.Command) {
	fmt.Printf("execute windows command: name = %s, alias = %s\n", command.Name(), command.Alias())
	command.DoOnWindows()
}
