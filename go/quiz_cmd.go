package main

import (
	"fmt"
)

// cmdQuiz 子命令分发
func cmdQuiz(args []string) error {
	sub := "dump"
	for _, a := range args {
		switch a {
		case "dump", "submit", "peek", "solve", "bank":
			sub = a
		}
	}
	only := intFlag(args, "--only", -1)
	courseID := intFlag(args, "--id", 0)
	dry := hasFlag(args, "--dry")
	// --id 先切课程，后续子命令自然用新的 target
	if courseID > 0 {
		c, err := sessionClient()
		if err != nil {
			return err
		}
		if _, err := switchCourse(c, courseID); err != nil {
			return err
		}
	}
	switch sub {
	case "dump":
		return cmdQuizDump()
	case "submit":
		return cmdQuizSubmit(only, dry)
	case "peek":
		return cmdQuizPeek(only)
	case "solve":
		return cmdQuizSolve(args)
	case "bank":
		return cmdQuizBank(args)
	}
	return fmt.Errorf("quiz 未知子命令：%s", sub)
}
