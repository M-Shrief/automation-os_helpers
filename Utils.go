package main

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

// Get the file that matches the target string from the searchPool of strings
// Returns error, if there's multiple matches or none
// I use it mostly to match files by thier titles, Like:
// 2016-10-12, ${specific title 1} [ID].description == ${specific title 1}.mp4
// 2016-10-12, ${specific title 1} [ID].description != ${specific title 2}.mp4
func MatchSearch(target string, searchPool []string) (string, error) {
	group := strings.Split(target, " ")
	targetMp := []string{}
	for i := 0; i < len(group); i++ {
		targetMp = append(targetMp, group[i])
	}

	var matched []string
	for i := 0; i < len(searchPool); i++ {
		item := searchPool[i]
		isMatched := true
		for j := len(targetMp) - 1; j > 0; j-- {
			idx := strings.Index(item, targetMp[j])
			if idx == -1 {
				isMatched = false
				break
			}
		}

		if isMatched == true {
			matched = append(matched, item)
		}
	}

	// Return an empty string, and don't do
	if len(matched) > 1 {
		return "", fmt.Errorf("Multiple matches")
	}
	if len(matched) < 1 {
		return "", fmt.Errorf("No Matches found")
	}
	return matched[0], nil
}

// Get the file that matches a unique string from the searchPool of strings
// Returns error, if there's multiple matches or none
func MatchSearchByUniqueStr(uniqueStr string, searchPool []string) (string, error) {
	var matched []string
	for i := 0; i < len(searchPool); i++ {
		item := searchPool[i]
		idx := strings.Index(item, uniqueStr)
		if idx == -1 {
			continue
		}
		matched = append(matched, item)
	}

	// Return an empty string, and don't do
	if len(matched) > 1 {
		return "", fmt.Errorf("Multiple matches")

	}
	if len(matched) < 1 {
		return "", fmt.Errorf("No Matches found")
	}
	return matched[0], nil
}

// Get all files which have one of the extensions in the specified root path.
func GetFilesByExt(root string, exts []string) []string {
	var a []string
	filepath.WalkDir(root, func(s string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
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

// Get all files which have the Unique String in its title, in the specified root path.
func GetFilesByUniqueStr(root string, uniqueStr string) []string {
	var a []string
	filepath.WalkDir(root, func(s string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		if strings.Index(d.Name(), uniqueStr) != -1 {
			a = append(a, s)
			return nil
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
