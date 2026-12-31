package main

import (
	"fmt"
	"tennis-ball-shooter/constants"
	"tennis-ball-shooter/states/auto"

	"github.com/LikeMyGames/FRC-Like-Robot/gobot/conn"
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/hardware"
	_ "github.com/LikeMyGames/FRC-Like-Robot/gobot/pathing/pathplanner"
	"github.com/LikeMyGames/FRC-Like-Robot/gobot/robot"
)

func main() {
	hardware.SetBatteryConfig(constants.Battery) // don't remove this line
	r := robot.NewRobot(constants.Robot)
	// ctrl0 := controller.NewController(constants.Controller0)
	// driveSubsystem := drive.New()
	// shooterSubsystem := shooter.New()
	// intakeSubsystem := intake.New()
	// r.AddPeriodic(func() {
	// 	controller.ReadController(ctrl0)
	// })

	conn.Start(r)

	// POWER_ON state
	// default state that gets loaded into
	// starts up all of the robots processes
	r.AddState("power_on", func(params any) {
		fmt.Println("checking status")
		// r.Disable()
		fmt.Println(r.Clock)
	}, nil).AddCondition("disabled", func(a any) bool {

		// return r.Status()
		return r.Clock > 5
	})

	// disabled state
	// the state the robot defaults to after the POWER_ON state
	// waits for the user to enable the robot from the dashboard
	r.AddState("disabled", func(a any) {
	}, nil).AddCondition("auto", func(a any) bool {
		return r.IsEnabled() && r.RunningMode == "auto"
	}).AddCondition("teleop", func(a any) bool {
		return r.IsEnabled() && r.RunningMode == "teleop"
	})

	r.AddState("auto", func(a any) {
		auto.Run()
	}, nil).AddInit(func(s *robot.State) {
		auto.Init()
	}).AddClose(func(s *robot.State) {

	}).AddCondition("disabled", func(a any) bool {
		return !r.IsEnabled()
	}).AddCondition("teleop", func(a any) bool {
		return r.IsEnabled() && r.RunningMode == "teleop"
	})

	r.AddState("teleop", func(a any) {

	}, nil).AddCondition("disabled", func(a any) bool {
		return !r.IsEnabled()
	}).AddCondition("auto", func(a any) bool {
		return r.IsEnabled() && r.RunningMode == "auto"
	})

	// ENABLE state
	// the state in which the robot is running
	// will fallback to IDLE state if a problem occurs
	// or will restart program if problem is too great
	// r.AddState("enabled", func(a any) {
	// 	driveSubsystem.Periodic()
	// 	shooterSubsystem.Periodic()
	// 	intakeSubsystem.Periodic()
	// 	// driveSubsystem.Drive(ctrl0.Values.LeftStick, ctrl0.Values.RightStick, true)

	// }, nil).AddCondition("idle", func(a any) bool {
	// 	return !r.IsEnabled()
	// }).AddInit(func(s *robot.State) {
	// 	// drive.SetTransEventTarget(ctrl0.GetEventTarget(controller.LeftStick))
	// 	// drive.SetRotEventTarget(ctrl0.GetEventTarget(controller.RightStick))
	// }).AddClose(func(s *robot.State) {
	// 	// drive.SetTransEventTarget("")
	// 	// drive.SetRotEventTarget("")
	// })
	// .AddEventListener(ctrl0.GetEventTarget(controller.Y), func(event any) {
	// 	shooterSubsystem.SpinUp(1)
	// }).AddEventListener(ctrl0.GetEventTarget(controller.X), func(event any) {
	// 	shooterSubsystem.SpinDown()
	// }).AddEventListener(ctrl0.GetEventTarget(controller.RightTrigger), func(event any) {
	// 	val := event.(float64)
	// 	if val > 0 {
	// 		shooterSubsystem.Shoot()
	// 	}
	// }).AddEventListener(ctrl0.GetEventTarget(controller.LeftShoulder), func(event any) {
	// 	shooterSubsystem.MoveAzimuthByOffset(constants.Shooter.MinAzimuthOffset)
	// }).AddEventListener(ctrl0.GetEventTarget(controller.RightShoulder), func(event any) {
	// 	shooterSubsystem.MoveAzimuthByOffset(-constants.Shooter.MinAzimuthOffset)
	// })

	// Starts the robots main loop
	// This loop starts at the StartingState defined in the NewRobot function
	r.Start()
}
