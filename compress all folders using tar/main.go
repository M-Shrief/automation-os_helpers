package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

func main() {
	path_to_folders := "./"
	path_to_compressed_folders := "./"
	regex_to_limit_folders_to_be_compressed := ""

	folders, err := os.ReadDir(path_to_folders)

	if err != nil {
		log.Fatal(err)
	}
	for _, f := range folders {
		if !f.IsDir() {
			continue
		}
		if regex_to_limit_folders_to_be_compressed != "" && !strings.Contains(f.Name(), regex_to_limit_folders_to_be_compressed) {
			continue
		}

		folder_info, _ := f.Info()
		// fmt.Println(folder_info.Name())
		// fmt.Println(folder_info.Size())
		// fmt.Println(folder_info.ModTime().Format("2006-01-02"))

		path_for_folder_to_be_compressed := fmt.Sprintf("%v%v", path_to_folders, folder_info.Name())
		new_name_for_compressed_folder := fmt.Sprintf("%v (%v).tar.gz", folder_info.Name(), folder_info.ModTime().Format("2006-01-02"))
		// fmt.Println(new_name_for_compressed_folder)
		path_for_new_compressed_folder := fmt.Sprintf("%v%v", path_to_compressed_folders, new_name_for_compressed_folder)

		// if the file is compressede already, skip it.
		if _, err := os.Stat(path_for_new_compressed_folder); !os.IsNotExist(err) {
			fmt.Printf("%v is already compressed\n", folder_info.Name())
			continue
		}

		fmt.Println("//////////////////////////")
		// tar (create gzipped archive) all files and directories in the current working directory recursively into a tarball compressed with gzip
		// command: `$ tar cvzf "/path/compressed_folder.tar.gz" "/path/folder_to_be_compressed"`

		args := []string{
			"cvzf",
			path_for_new_compressed_folder,
			path_for_folder_to_be_compressed,
		}

		output, err := RunCMD("tar", args, true)
		if err != nil {
			fmt.Println("Error:", output)
		} else {
			fmt.Printf("%v has been compressed\n", folder_info.Name())
		}
		fmt.Println("//////////////////////////")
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
