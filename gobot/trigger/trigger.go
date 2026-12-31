package trigger

import (
	"uuid"

	"github.com/LikeMyGames/FRC-Like-Robot/gobot/command"
)

type (
	Trigger struct {
		uid           uuid.UUID
		condition     func() bool
		whileTrue     []command.Command
		whileFalse    []command.Command
		onTrue        []command.Command
		onFalse       []command.Command
		toggleOnTrue  []command.Command
		toggleOnFalse []command.Command
	}

	EventLoop struct {
		triggers map[uuid.UUID]*Trigger
	}
)

func NewEventLoop() *EventLoop {
	l := new(EventLoop)

	return l
}

func (l EventLoop) NewTrigger(condition func() bool) *Trigger {
	t := new(Trigger)

	t.uid = uuid.NewV7()
	t.condition = condition

	return t
}

func (t *Trigger) WhileTrue(command command.Command) *Trigger {
	t.whileTrue = append(t.whileTrue, command)
	return t
}

func (t *Trigger) WhileFalse(command command.Command) *Trigger {
	t.whileFalse = append(t.whileFalse, command)
	return t
}

func (t *Trigger) OnTrue(command command.Command) *Trigger {
	t.onTrue = append(t.onTrue, command)
	return t
}

func (t *Trigger) OnFalse(command command.Command) *Trigger {
	t.onFalse = append(t.onFalse, command)
	return t
}

func (t *Trigger) ToggleOnTrue(command command.Command) *Trigger {
	t.toggleOnTrue = append(t.toggleOnTrue, command)
	return t
}

func (t *Trigger) ToggleOnFalse(command command.Command) *Trigger {
	t.toggleOnFalse = append(t.toggleOnFalse, command)
	return t
}

func (t *Trigger) And(condition func() bool) *Trigger {
	t.condition = func() bool {
		return t.condition() && condition()
	}
	return t
}

func (t *Trigger) Or(condition func() bool) *Trigger {
	t.condition = func() bool {
		return t.condition() || condition()
	}
	return t
}

func (t *Trigger) Negate() *Trigger {
	t.condition = func() bool {
		return !t.condition()
	}
	return t
}

// func (t *Trigger) Debounce(delay time.Time) *Trigger {

// }

// func (t *Trigger) DebounceType(delay time.Time) *Trigger {

// }

// func (t *Trigger) MultiPress(requiredPresses int, timeWindow time.Time) *Trigger {

// }

func (t *Trigger) GetAsBoolean() bool {
	return t.condition()
}
