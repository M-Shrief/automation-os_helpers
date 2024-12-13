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

	updateContentFiles(contentFiles)
}

func updateContentFiles(contentFiles []string) {
	for _, e := range contentFiles {
		fmt.Println("//////////////////////////")
		fmt.Println(e)

		id := e[strings.Index(e, "[")+1 : strings.Index(e, "]")]
		if len(id) > 20 {
			continue
		}

		ytdlp_args := []string{
			"--skip-download",
			"--write-description",
			"-o",
			"%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s].%(ext)s",
			fmt.Sprintf("https://www.youtube.com/watch?v=%v", id),
		}

		ytdlp_output, err := RunCMD("yt-dlp", ytdlp_args, true)
		if err != nil {
			fmt.Println("Error:", ytdlp_output)
		} else {
			fmt.Printf("Added new title %v\n", id)
		}
		fmt.Println("---")

		updateVideoFiles(id)
		fmt.Println("//////////////////////////")
	}

}

func updateVideoFiles(id string) {
	pDesc := fmt.Sprintf("*%v].description", id)
	files, _ := filepath.Glob(pDesc)
	descFile := files[0]

	pattern := fmt.Sprintf("*%v*", id)
	files, _ = filepath.Glob(pattern)
	for _, f := range files {
		ext := filepath.Ext(f)
		if ext != ".description" {
			newFormat := fmt.Sprintf("%v%v", descFile[0:len(descFile)-len(".description")], ext)

			mv_output, err := RunCMD("mv", []string{f, newFormat}, true)
			if err != nil {
				fmt.Println("Error:", mv_output)
			} else {
				fmt.Printf("Updated Formate: %v\n", newFormat)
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
