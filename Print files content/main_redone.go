package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Delete old files
	files, err := filepath.Glob("../*.html")
	if err != nil {
		panic(err)
	}
	for _, f := range files {
		os.Remove(f)
	}

	// overview over the structure of the files
	args := []string{
		"-J",
		fmt.Sprintf("../../"),
		"--dirsfirst",
		"--du",
		"-L",
		"1",
		"-o",
		fmt.Sprint("../00, main.json"),
	}
	output, err := RunCMD("tree", args, true)

	if err != nil {
		fmt.Println("Error:", output)
	} else {
		fmt.Printf("main.json has been written")
	}

	// Output all the content of each folder
	entries, err := os.ReadDir("../..")
	if err != nil {
		fmt.Printf("Error reading File: %v", err)
	}

	// Results: tree -J "Air Forces" -h --dirsfirst --du -o 'Air Forces.json'
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if e.Name() == "Websites" {
			continue
		}
		args := []string{
			"-J",
			fmt.Sprintf("../../%v", e.Name()),
			"--dirsfirst",
			"-h",
			"--du",
			"-o",
			fmt.Sprintf("../%v.json", e.Name()),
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
	out = string(b)

	if debug {
		fmt.Println(strings.Join(cmd.Args[:], " "))

		if err != nil {
			fmt.Println("RunCMD ERROR")
			fmt.Println(out)
		}
	}

	return
}
