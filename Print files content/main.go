package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"slices"
)

func main() {
	entries, err := os.ReadDir(".")
	if err != nil {
		fmt.Printf("Error reading File: %v", err)
	}

	limit_to_1_level := []string{""}

	// Results: tree -J directory -h --dirsfirst --du -o directory.json
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		args := []string{}

		if slices.Contains(limit_to_1_level, e.Name()) {
			args = []string{
				"-J",
				fmt.Sprintf("./%v", e.Name()),
				"--dirsfirst",
				"-h",
				"--du",
				"-L",
				"1",
				"-o",
				fmt.Sprintf("./%v.json", e.Name()),
			}
		} else {
			args = []string{
				"-J",
				fmt.Sprintf("./%v", e.Name()),
				"--dirsfirst",
				"-h",
				"--du",
				"-o",
				fmt.Sprintf("./%v.json", e.Name()),
			}

		}
		output, err := RunCMD("tree", args, true)

		if err != nil {
			fmt.Println("Error:", output)
		} else {
			fmt.Printf("%v has been written", e)
		}
	}
}

// RunCMD is a simple wrapper around terminal commands
func RunCMD(path string, args []string, debug bool) (out string, err error) {

	cmd := exec.Command(path, args...)

	var b []byte
	b, err = cmd.CombinedOutput()
	if err != nil {

	}
	out = string(b)

	if debug {
		fmt.Println(strings.Join(cmd.Args[:], " "))

		if err != nil {
			fmt.Printf("RunCMD ERROR: %v", err)
			fmt.Println(out)
		}
	}

	return
}
