package auto

import (
	"tennis-ball-shooter/commands/extend_intake"
	"tennis-ball-shooter/commands/retract_intake"

	"github.com/LikeMyGames/FRC-Like-Robot/gobot/pathing/pathplanner"
)

func init() {
	pathplanner.RegisterCommand("Extend Intake", extend_intake.Get())
	pathplanner.RegisterCommand("Retract Intake", retract_intake.Get())
}

func Init() {

}

func Run() {

}
