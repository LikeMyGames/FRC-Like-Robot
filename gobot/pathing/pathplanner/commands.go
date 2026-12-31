package pathplanner

import (
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/command"
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/trigger"
)

var (
	namedCommands map[string]*command.Command
	eventLoop     *trigger.EventLoop
)

func init() {
	eventLoop = trigger.NewEventLoop()
}

// func NewCommand(function func(any), argument any) *NamedCommand {
// 	return &NamedCommand{
// 		Function: function,
// 		Argument: argument,
// 	}
// }

func RegisterCommand(name string, command *command.Command) {
	// namedCommands[name] = command
	// eventLoop.NewTrigger()
}

func HasCommand(name string) bool {
	for s := range namedCommands {
		if s == name {
			return true
		}
	}
	return false
}

func RunCommand(name string) {
	if HasCommand(name) {
		// namedCommands[name].Function(namedCommands[name].Argument)
	}
}
