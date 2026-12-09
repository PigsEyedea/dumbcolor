package dumbcolor

import (
	"fmt"
	"errors"
	)

var cm = map[string]string{
	"black":"\033[30m",
	"red":"\033[31m",
	"green":"\033[32m",
	"yellow":"\033[33m",
	"blue":"\033[34m",
	"magenta":"\033[35m",
	"cyan":"\033[36m",
	"white":"\033[37m",
}

const reset = "\033[0m"

func DCPrintln(text,color string) error {

	defer fmt.Print(reset)
	ansiCode,ok := cm[color]
	if !ok {
		msg := "The color you selected is not supported. Pick from black,blue,red,green,yellow,magenta,cyan,and white"
		return errors.New(msg)
	}
	fmt.Print(ansiCode)
	fmt.Println(text)
	return nil	
}

func DCPrint(text,color string) error {

	defer fmt.Print(reset)
	ansiCode,ok := cm[color]
	if !ok {
		msg := "The color you selected is not supported. Pick from black,blue,red,green,yellow,magenta,cyan,and white"
		return errors.New(msg)
	}
	fmt.Print(ansiCode)
	fmt.Print(text)
	return nil	
}
