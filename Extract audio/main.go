package main

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Get all video files
	extensions := []string{".mp4", ".m4a", ".webm"}
	files := GetFilesByExt(".", extensions)

	// Extract audio in m4a format with ffmpeg -i video.mp4 -map 0:a -acodec copy audio.m4a
	for _, e := range files {
		fmt.Println("//////////////////////////")
		args := []string{
			"-i",
			fmt.Sprintf("%v", e),
			"-map",
			"0:a",
			"-acodec",
			"copy",
			fmt.Sprintf("%v.m4a", e[0:len(e)-4]),
		}

		// fmt.Println(args)

		output, err := RunCMD("ffmpeg", args, true)
		fmt.Println("---")

		if err != nil {
			fmt.Println("Error:", output)
		} else {
			fmt.Printf("%v's audio has been extracted\n", e)
		}
		fmt.Println("//////////////////////////")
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
