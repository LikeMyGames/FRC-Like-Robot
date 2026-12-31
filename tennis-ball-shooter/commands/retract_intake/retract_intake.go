package retract_intake

import (
	"tennis-ball-shooter/subsystems/intake"

	"github.com/LikeMyGames/FRC-Like-Robot/gobot/command"
)

func Get() *command.Command {
	return &command.Command{Init: initialize, Execute: execute, End: end, IsFinished: isFinished}
}

func initialize() {
	intake.GetInstance().ExtensionMotor.SetAngle(0)
}

func execute() {

}

func end() {

}

func isFinished() bool {
	return true
}
