package util

import "github.com/spf13/cobra"

type Task func(cmd *cobra.Command, args []string) error

func (a Task) Then(b Task) Task {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	default:
		return func(cmd *cobra.Command, args []string) error {
			err := a(cmd, args)
			if err == nil {
				err = b(cmd, args)
			}
			return err
		}
	}
}

func (a Task) Do(cmd *cobra.Command, args []string) error {
	if a == nil {
		return nil
	}
	return a(cmd, args)
}

func Of(tasks ...Task) Task {
	switch len(tasks) {
	case 0:
		return nil
	case 1:
		return tasks[0]
	default:
		var t Task
		for _, task := range tasks {
			t = t.Then(task)
		}
		return t
	}
}
