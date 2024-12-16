package main

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Get All mp3 audio files
	files := GetFilesByExt(".", []string{".mp3"})

	for _, e := range files {
		fmt.Println("//////////////////////////")
		// Compress mp3 and convert it to m4a: ffmpeg -i audio.mp3 -c:a aac audio.m4a
		args := []string{
			"-i",
			fmt.Sprintf("%v", e),
			"-c:a",
			"aac",
			fmt.Sprintf("%v%v", e[:len(e)-len(".mp4")], ".m4a"),
		}

		// Compress mp3 by changing its bitrate, mainly 128k bitrate: ffmpeg -i input.mp3 -b:a 128k output.mp3
		// args := []string{
		// 	"-i",
		// 	fmt.Sprintf("%v", e),
		// 	"-b:a",
		// 	"128k",
		// 	fmt.Sprintf("compressed-%v", e),
		// }

		output, err := RunCMD("ffmpeg", args, true)
		if err != nil {
			fmt.Println("Error:", output)
		} else {
			fmt.Printf("%v has been compressed\n", e)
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
