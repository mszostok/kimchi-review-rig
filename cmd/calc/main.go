package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	app "github.com/mszostok/kimchi-review-rig"
)

func parseArgs(args []string) (string, int, int, error) {
	if len(args) != 3 {
		return "", 0, 0, fmt.Errorf("usage: calc <add|sub|mul|div> <a> <b>")
	}

	op := args[0]
	switch op {
	case "add", "sub", "mul", "div":
	default:
		return "", 0, 0, fmt.Errorf("unknown operation %q", op)
	}

	a, err := strconv.Atoi(args[1])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid integer %q", args[1])
	}
	b, err := strconv.Atoi(args[2])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid integer %q", args[2])
	}

	return op, a, b, nil
}

func run(args []string) (int, error) {
	op, a, b, err := parseArgs(args)
	if err != nil {
		return 0, err
	}

	switch op {
	case "add":
		return app.Add(a, b), nil
	case "sub":
		return app.Sub(a, b), nil
	case "mul":
		return app.Mul(a, b), nil
	case "div":
		return app.Div(a, b)
	default:
		return 0, fmt.Errorf("unknown operation %q", op)
	}
}

func main() {
	result, err := run(os.Args[1:])
	if err != nil {
		if errors.Is(err, app.ErrDivisionByZero) {
			err = app.ErrDivisionByZero
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Println(result)
}
