package drive_types

import (
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/controller"
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/drive/swerve"
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/state_machine"
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/utils/mathutils"
)

type Constants struct {
	PositionalPidP float64
	PositionalPidI float64
	PositionalPidD float64

	Swerve swerve.Config
}

type MotorConfigs struct {
}

type DriveSubsystem struct {
	SwerveDrive      *swerve.SwerveDrive
	Pose             mathutils.Pose2D
	StateMachine     *state_machine.StateMachine
	DriverController *controller.Controller
}

type DriveState interface {
	GetDriveCommand() (mathutils.Vector2D, mathutils.Vector2D, bool)
}
