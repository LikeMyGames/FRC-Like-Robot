package teleop

import (
	drive_types "tennis-ball-shooter/subsystems/drive/types"

	"github.com/LikeMyGames/FRC-Like-Robot/gobot/controller"
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/utils/mathutils"
)

type Teleop struct {
	name             string
	driveSubsystem   *drive_types.DriveSubsystem
	driveFunc        func(trans, rot mathutils.Vector2D, worldRelative bool)
	driverController *controller.Controller
}

func Get(driveSubsystem *drive_types.DriveSubsystem, driveFunc func(trans, rot mathutils.Vector2D, worldRelative bool), driverController *controller.Controller) *Teleop {
	s := new(Teleop)
	s.name = "TELEOP"
	s.driveSubsystem = driveSubsystem
	s.driveFunc = driveFunc

	return s
}

func (s *Teleop) GetName() string {
	return s.name
}

func (s *Teleop) Initialize() {

}

func (s *Teleop) Execute() {
	s.driveFunc(s.driverController.Values.LeftStick, s.driverController.Values.RightStick, true)
}

func (s *Teleop) End() {

}

func (s *Teleop) GetSwitches() map[string]func() bool {
	return map[string]func() bool{
		"AUTO": toAuto,
	}
}

func toAuto() bool {
	return false
}
