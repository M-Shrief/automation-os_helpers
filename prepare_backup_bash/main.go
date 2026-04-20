package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

// General
var (
	mount_point = "/run/media/m-shrief"
	backup_from = "Storage125"
	backup_to   = "ExtStorage85"
	backup_dir  = fmt.Sprintf("\"%s/%s/not-synced/\"", mount_point, backup_to)
)

// Rsync
var (
	base_options = []string{
		"--verbose",
		"--archive",
		"--mkpath",
		// "--log-file=./logs.txt",
		"-P",
	}

	mirror_options = []string{
		"--delete",
		// "--backup",
		// "--backup-dir=" + backup_dir,
	}

	file_options = base_options
	dir_options  = append(base_options, mirror_options...)
)

func main() {
	// Create or truncate the file
	sh_path := fmt.Sprintf("%s/%s/backup.sh", mount_point, backup_from)
	file, err := os.Create(sh_path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Initiate the first line needed for the script
	_, err = fmt.Fprintf(file, "#!/bin/bash\n\n")
	if err != nil {
		log.Fatal(err)
	}
	backup_list := read_txt_file()

	for _, item := range backup_list {
		item_is_dir, err := is_dir(item)
		if err != nil {
			continue
		}

		line_elms := []string{"rsync"}
		var src, dest string
		if item_is_dir {
			item = item + "/"
			line_elms = append(line_elms, dir_options...)
		} else {
			line_elms = append(line_elms, file_options...)
		}
		src = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_from, item)
		dest = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_to, item)
		line_elms = append(line_elms, src, dest, "\n")

		line_to_write := strings.Join(line_elms, " ")
		// fmt.Println(item)
		_, err = file.WriteString(line_to_write)
		if err != nil {
			log.Fatal(err)
		}
	}

	// // Write the single line of text
	// _, err = file.WriteString("#!/bin/bash\necho 'Hello World'\n")
	// if err != nil {
	// 	log.Fatal(err)
	// }

}

func read_txt_file() []string {
	file_path := fmt.Sprintf("%s/%s/0.txt", mount_point, backup_from)
	file, err := os.Open(file_path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// 'lines' is now a []string containing each line from the file.
	fmt.Println(lines)
	return lines
}

func is_dir(relative_path string) (result bool, err error) {
	path := fmt.Sprintf("%s/%s/%s", mount_point, backup_from, relative_path)
	info, err := os.Stat(path)
	if err != nil {
		fmt.Errorf("Error: %s", err)
		return false, err
	}
	if info.IsDir() {
		return true, nil
	} else {
		return false, nil
	}
}
