package command

import (
	"fmt"
	"os/exec"
)

// ShutDownCommand 关机命令
type ShutDownCommand struct {
	// 关机延迟时间, 单位: ms
	DelayTime int64
}

func (command *ShutDownCommand) DoOnWindows() {
	fmt.Printf("do on windows shutdown command: delay time is %ds\n", command.DelayTime)
	err := exec.Command("shutdown", "/s", "/t", fmt.Sprintf("%d", command.DelayTime)).Run()
	if err != nil {
		fmt.Printf("shutdown command error: %s\n", err.Error())
		return
	}
	fmt.Printf("shutdown command execute success\n")
}

func (command *ShutDownCommand) Name() string {
	return "shutdown"
}

func (command *ShutDownCommand) Alias() string {
	return "关机命令"
}
