// This script update the content title to standardized form: %(upload_time)s, %(title)s [%(id)s].%(ext)s
// It uses the ID emeded in content title, and it assumes the content is from Youtube.
// Then it downloads its file description in the standardized form and uses it to update the content
package main

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Get All content files
	extensions := []string{".mp4", ".m4a", ".webm"}
	contentFiles := GetFilesByExt(".", extensions)

	for _, contentFile := range contentFiles {
		fmt.Println("//////////////////////////")
		fmt.Println(contentFile)
		contentFileExt := filepath.Ext(contentFile) // content file's extension
		// Get the file ID, assuming it's in this format: title [id].ext
		contentFileID := contentFile[strings.Index(contentFile, "[")+1 : strings.Index(contentFile, "]")]
		if len(contentFileID) > 20 {
			continue
		}

		// Download the new description file in the standard format
		fmt.Println("---")
		ytdlp_args := []string{
			"--skip-download",
			"--write-description",
			"-o",
			"%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s].%(ext)s",
			fmt.Sprintf("https://www.youtube.com/watch?v=%v", contentFileID),
		}
		ytdlp_output, err := RunCMD("yt-dlp", ytdlp_args, true)
		if err != nil {
			fmt.Println("Error:", ytdlp_output)
		} else {
			fmt.Printf("Added new title %v\n", contentFileID)
		}
		fmt.Println("---")

		// Get files that match the ID (content file and its description file)
		FilesByID := GetFilesByUniqueStr(".", contentFileID)
		for _, item := range FilesByID {
			ext := filepath.Ext(item)
			// If it's the new description file use it to update the content file
			if ext == ".description" {
				newFormat := fmt.Sprintf("%v%v", item[0:len(item)-len(".description")], contentFileExt)
				mv_output, err := RunCMD("mv", []string{contentFile, newFormat}, true)
				if err != nil {
					fmt.Println("Error:", mv_output)
				} else {
					fmt.Printf("Updated Formate: %v\n", newFormat)
				}
			}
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
