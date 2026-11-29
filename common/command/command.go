package command

// Command 抽象命令类
type Command interface {
	// DoOnWindows windows平台执行命令
	DoOnWindows()
	// Name 命令名称
	Name() string
	// Alias 命令别名
	Alias() string
}

// Executor 命令执行器
type Executor interface {
	Execute(command Command)
}
