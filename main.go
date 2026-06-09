package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

func main() {
	inputBytes, err := io.ReadAll(os.Stdin)
	if err != nil || len(inputBytes) == 0 || inputBytes[len(inputBytes)-1] != '\n' {
		fmt.Println("Not a quad function")
		return
	}

	input := string(inputBytes)
	var lines []string
	start := 0

	for i := 0; i <= len(inputBytes)-1; i++ {
		if inputBytes[i] == '\n' {
			tempLine := string(inputBytes[start:i])
			lines = append(lines, tempLine)
			start = i + 1
		}
	}

	if start < len(inputBytes) {
		lines = append(lines, string(inputBytes[start:]))
	} else if start == len(inputBytes) {
		lines = append(lines, "")
	}

	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	if len(lines) == 0 || len(lines[0]) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	x := len(lines[0])
	y := len(lines)

	for _, line := range lines {
		if len(line) != x {
			fmt.Println("Not a quad function")
			return
		}
	}

	quads := []string{"./quadA", "./quadB", "./quadC", "./quadD", "./quadE"}
	var answer []string

	for _, quad := range quads {
		goRun := exec.Command(quad, intToString(x), intToString(y))

		outputBytes, err := goRun.Output()
		if err != nil {
			continue
		}

		quadInput := string(outputBytes)
		runesQuad := []rune(quad)

		isEqual := true

		if len(quadInput) != len(input) {
			isEqual = false
		} else {
			for i := 0; i < len(quadInput); i++ {
				if quadInput[i] != input[i] {
					isEqual = false
					break
				}
			}
		}

		if isEqual == true {
			quadArguments := runesQuad[2:]
			strQuad := string(quadArguments)
			answerStr := "[" + strQuad + "] [" + intToString(x) + "] [" + intToString(y) + "]"
			answer = append(answer, answerStr)
		}
	}

	if len(answer) == 0 {
		fmt.Println("Not a quad function")
	} else {
		var result string

		for i := 0; i < len(answer); i++ {
			if i > 0 {
				result += " || "
			}
			result = result + answer[i]
		}

		fmt.Println(result)
	}
}

func intToString(n int) string {
	if n == 0 {
		return "0"
	}

	var result []byte

	for n > 0 {
		remainder := n % 10
		char := '0' + byte(remainder)
		result = append([]byte{char}, result...)
		n = n / 10
	}
	return string(result)
}
