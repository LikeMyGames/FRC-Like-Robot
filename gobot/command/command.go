package command

import "sync"

type (
	Command struct {
		Init       func()
		Execute    func()
		End        func()
		IsFinished func() bool
	}
)

func New(init, execute, end func(), isFinished func() bool) *Command {
	c := new(Command)

	c.Init = init
	c.Execute = execute
	c.End = end
	c.IsFinished = isFinished

	return c
}

func Sequential(commands ...*Command) *Command {
	c := new(Command)

	i := 0

	getActive := func() int {
		return i
	}

	next := func() {
		i++
	}

	c.Init = func() {
		for _, v := range commands {
			v.Init()
		}
	}

	c.Execute = func() {
		if commands[getActive()].IsFinished() {
			next()
		}
		commands[getActive()].Execute()
	}

	c.End = func() {
		commands[getActive()].End()
	}

	c.IsFinished = func() bool {
		return commands[len(commands)-1].IsFinished()
	}

	return c
}

func Parallel(commands ...*Command) *Command {
	c := new(Command)

	c.Init = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.Init)
		}

		wg.Wait()
	}

	c.Execute = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.Execute)
		}

		wg.Wait()
	}

	c.End = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.End)
		}

		wg.Wait()
	}

	c.IsFinished = func() bool {
		for _, v := range commands {
			if v.IsFinished() {
				return true
			}
		}
		return false
	}

	return c
}

func Race(commands ...Command) *Command {
	c := new(Command)

	c.Init = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.Init)
		}

		wg.Wait()
	}

	c.Execute = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.Execute)
		}

		wg.Wait()
	}

	c.End = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.End)
		}

		wg.Wait()
	}

	c.IsFinished = func() bool {
		for _, v := range commands {
			if v.IsFinished() {
				return true
			}
		}
		return false
	}

	return c
}

func Deadline(commands ...*Command) *Command {
	c := new(Command)

	c.Init = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.Init)
		}

		wg.Wait()
	}

	c.Execute = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.Execute)
		}

		wg.Wait()
	}

	c.End = func() {
		wg := new(sync.WaitGroup)

		for _, v := range commands {
			wg.Go(v.End)
		}

		wg.Wait()
	}

	c.IsFinished = func() bool {
		return commands[0].IsFinished()
	}

	return c
}
