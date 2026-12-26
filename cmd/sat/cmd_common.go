package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func loadScheme(path string, stderr io.Writer) (core.Scheme, string, error) {
	s, hash, err := schemejson.Load(path)
	if err != nil {
		failLoad(err, stderr)
		return core.Scheme{}, "", err
	}
	if err := application.CheckRecordedBusLoad(s); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return core.Scheme{}, "", err
	}
	return s, hash, nil
}

func failCompareReport(err error, stderr io.Writer) int {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		failLoad(err, stderr)
		return 1
	}
	return failRun(err, stderr)
}

func failRun(err error, stderr io.Writer) int {
	var input *core.InputError
	if errors.As(err, &input) {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
	} else {
		fmt.Fprintf(stderr, "估算未完成: %s\n", err)
	}
	return 1
}
