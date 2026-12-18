package main

import (
	"fmt"
)

// cmdQuiz 子命令分发
func cmdQuiz(args []string) error {
	var words []string
	for _, a := range args {
		if len(a) > 0 && a[0] == '-' {
			continue
		}
		words = append(words, a)
	}
	if len(words) == 0 {
		printCommandHelp("quiz")
		return nil
	}
	sub := words[0]
	switch sub {
	case "dump", "submit", "peek", "solve", "bank":
	default:
		return fmt.Errorf("quiz 未知子命令 %q，可用 dump / solve / submit / peek / bank", sub)
	}
	if len(words) > 1 {
		return fmt.Errorf("多余的参数 %q，执行 hsc quiz %s --help 查看用法", words[1], sub)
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
		return cmdQuizDump(only)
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
