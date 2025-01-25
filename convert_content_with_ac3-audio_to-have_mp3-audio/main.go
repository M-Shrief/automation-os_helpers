// New Scripts to adjust videos that have AC3 audio format that doesn't work in browser.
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

	for _, e := range files {
		fmt.Println("//////////////////////////")
		// Extract audio in AC3 format: ffmpeg -i video.mp4 -map 0:a -acodec copy audio.ac3
		args1 := []string{
			"-i",
			fmt.Sprintf("%v", e),
			"-map",
			"0:a",
			"-acodec",
			"copy",
			fmt.Sprintf("%v.ac3", e[0:len(e)-4]),
		}

		output1, err := RunCMD("ffmpeg", args1, true)
		fmt.Println("---")
		if err != nil {
			fmt.Println("Can't extract audio, error:", output1)
		}

		// Convert AC3 format to mp3 format: ffmpeg -i audio.ac3 -c:a libmp3lame audio.mp3
		args2 := []string{
			"-i",
			fmt.Sprintf("%v.ac3", e[0:len(e)-4]),
			"-c:a",
			"libmp3lame",
			fmt.Sprintf("%v.mp3", e[0:len(e)-4]),
		}

		output2, err := RunCMD("ffmpeg", args2, true)
		fmt.Println("---")
		if err != nil {
			fmt.Println("Can't extract audio, error:", output2)
		}

		// then add the new mp3 audio stream to the video, with a new output file: ffmpeg -i video.mp4 -i new_audio.mp3 -c:v copy -c:a aac -map 0:v -map 1:a new_video-name.mp4
		args3 := []string{
			"-i",
			fmt.Sprintf("%v", e),
			"-i",
			fmt.Sprintf("%v.mp3", e[0:len(e)-4]),
			"-c:v",
			"copy",
			"-c:a",
			"aac",
			"-map",
			"0:v",
			"-map",
			"1:a",
			fmt.Sprintf("new-%v.mp4", e[0:len(e)-4]),
		}

		output3, err := RunCMD("ffmpeg", args3, true)
		fmt.Println("---")
		if err != nil {
			fmt.Println("Can't add mp3 audio to the video, error:", output3)
		} else {
			fmt.Println("Added new audio stream successfully, find it at:", fmt.Sprintf("new-%v.mp4", e[0:len(e)-4]))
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
