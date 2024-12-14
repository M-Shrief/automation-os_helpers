// This file is used to standardize content's title format:  %(upload_time)s, %(title)s [%(id)s].%(ext)s
// It assumes that you downloaded the description file as a shortcut to extract
// the content metadata and its title is in the standard format.
package main

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Get All description files
	descFiles := GetFilesByExt(".", []string{".description"})

	for _, e := range descFiles {
		fmt.Println("//////////////////////////")
		// Get the title without its upload_time prefix and the it's ID in the end
		abs_title := e[12:strings.Index(e, "[")]
		// Get the matched file, if found.
		matchedFile, err := GetContentFile(abs_title)
		if err != nil {
			fmt.Printf("Couldn't match: %v, because: %v\n", abs_title, err.Error())
			continue
		}
		// Extract the matched file extension, like mp4, m4a...etc
		matchedFileExt := filepath.Ext(matchedFile)
		// extract the new format from description file and adjusting the extension as found in the matched file
		newFormat := fmt.Sprintf("%v%v", e[0:len(e)-len(".description")], matchedFileExt)
		// change the name of the content file
		mv_output, err := RunCMD("mv", []string{matchedFile, newFormat}, true)
		if err != nil {
			fmt.Println("Error:", mv_output)
		} else {
			fmt.Printf("Used: %v, Updated: %v\n", e, newFormat)
		}
		fmt.Println("//////////////////////////")
	}
}

// Get the content file using the absolute title without upload_time & ID,
// searching in multiple formats: .mp4, .m4a, .webm
func GetContentFile(abs_title string) (string, error) {
	extensions := []string{".mp4", ".m4a", ".webm"}
	files := GetFilesByExt(".", extensions)

	return MatchSearch(abs_title, files)
}

// Get the file that matches the target string from the searchPool of strings
// Returns error, if there's multiple matches or none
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
