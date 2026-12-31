package auto

import (
	drive_types "tennis-ball-shooter/subsystems/drive/types"

	"github.com/LikeMyGames/FRC-Like-Robot/gobot/utils/mathutils"
)

type Auto struct {
	name           string
	driveSubsystem *drive_types.DriveSubsystem
	driveFunc      func(trans, rot mathutils.Vector2D, worldRelative bool)
}

func Get(driveSubsystem *drive_types.DriveSubsystem, driveFunc func(trans, rot mathutils.Vector2D, worldRelative bool)) *Auto {
	s := new(Auto)
	s.name = "AUTO"
	s.driveSubsystem = driveSubsystem
	s.driveFunc = driveFunc

	return s
}

func (s *Auto) GetName() string {
	return s.name
}

func (s *Auto) Initialize() {

}

func (s *Auto) Execute() {

}

func (s *Auto) End() {

}

func (s *Auto) GetSwitches() map[string]func() bool {
	return map[string]func() bool{
		"TELEOP": toTeleop,
	}
}

func toTeleop() bool {
	return true
}
