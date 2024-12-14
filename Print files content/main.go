// This script assumes you made a file like "root/MapContent" with the script inside it MapContent.
// This scripts map the content in root path == "../.."",
// Then it delete all the previos output in MapContent file, if found
// Then it maps all the content found in root, and output it in JSON format in MapContent file
package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Delete old files
	files := GetFilesByExt("../", []string{".json"})
	for _, f := range files {
		os.Remove(f)
	}

	entries, err := os.ReadDir("../..")
	if err != nil {
		fmt.Printf("Error reading File: %v", err)
	}

	// Results: tree -J "Air Forces" -h --dirsfirst --du -o 'Air Forces.json'
	for _, e := range entries {
		if e.IsDir() == false {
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

// Get all files which have one of the extensions in the specified root path.
func GetFilesByExt(root string, exts []string) []string {
	var a []string
	filepath.WalkDir(root, func(s string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		for i := 0; i < len(exts); i++ {
			if filepath.Ext(d.Name()) == exts[i] {
				a = append(a, s)
				return nil
			}
		}
		return nil
	})
	return a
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
