// automation for creating bash scripts containing rsync commands to preform the backup process.
// Notes:
// - When preforming backup we use --delete option, but when preforming Synthetic Full Backup we don't use it. As some backups contain content that complete other collection in another backup.
// - We need to escape paths in .sh files, so we surround it with \" --> \"$path\", but in go modules - like os.Stat(path) we don't need to escape them.
//

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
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
		// "--backup-dir=" + not_synced_path,
	}

	file_options          = base_options
	dir_options           = append(base_options, mirror_options...)
	synthetic_full_option = base_options // IMPORTANT: used without --delete option
)

// General
var (
	mount_point     = "/run/media/m-shrief"
	backup_sender   = "Storage125"
	backup_receiver = "ExtStorage85"
	// Place backup.sh & backup.txt in the in the directio
	// backup_txt_path = fmt.Sprintf("\"%s/%s/backup.txt\"", mount_point, backup_receiver)
	// backup_sh_path  = fmt.Sprintf("\"%s/%s/backup.sh\"", mount_point, backup_receiver)
	not_synced_path = fmt.Sprintf("\"%s/%s/not-synced/\"", mount_point, backup_receiver)
)

func main() {
	// Create or truncate the file
	sh_path := fmt.Sprintf("%s/%s/backup.sh", mount_point, backup_sender)
	file, err := os.Create(sh_path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Open the file in append mode, without overwriting old data
	// file, err := os.OpenFile(sh_path os.O_APPEND|os.O_WRONLY, 0644)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer file.Close()

	// Initiate the first line needed for the script
	_, err = fmt.Fprintf(file, "#!/bin/bash\n\n")
	if err != nil {
		log.Fatal(err)
	}

	write_rsync_commands(file, mount_point, backup_sender)

	// Seperation
	_, err = fmt.Fprintf(file, "\n\n")
	if err != nil {
		log.Fatal(err)
	}

	write_rsync_commands(file, mount_point, backup_sender)

	// backup_list := read_txt_file()
	// for _, item := range backup_list {
	// 	item_is_dir, err := is_dir(item)
	// 	if err != nil {
	// 		continue
	// 	}

	// 	line_elms := []string{"rsync"}
	// 	var src, dest string
	// 	if item_is_dir {
	// 		item = item + "/"
	// 		line_elms = append(line_elms, dir_options...)
	// 	} else {
	// 		line_elms = append(line_elms, file_options...)
	// 	}
	// 	src = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_sender, item)
	// 	dest = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_receiver, item)
	// 	line_elms = append(line_elms, src, dest, "\n")

	// 	line_to_write := strings.Join(line_elms, " ")
	// 	// fmt.Println(item)
	// 	_, err = file.WriteString(line_to_write)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// }

	// // Write the single line of text
	// _, err = file.WriteString("#!/bin/bash\necho 'Hello World'\n")
	// if err != nil {
	// 	log.Fatal(err)
	// }
}

func write_rsync_commands(file *os.File, mount_point, backup_sender string) {
	backup_list := read_txt_file(mount_point, backup_sender)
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
		src = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_sender, item)
		dest = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_receiver, item)
		line_elms = append(line_elms, src, dest, "\n")

		line_to_write := strings.Join(line_elms, " ")
		// fmt.Println(item)
		_, err = file.WriteString(line_to_write)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func read_txt_file(mount_point, backup_sender string) []string {
	file_path := fmt.Sprintf("%s/%s/backup.txt", mount_point, backup_sender)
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

	// 'lines' is now a []string containing each line from the file, each line has an the command, args as on item each
	// fmt.Println(lines)
	return lines
}

func is_dir(relative_path string) (result bool, err error) {
	path := fmt.Sprintf("%s/%s/%s", mount_point, backup_sender, relative_path)
	info, err := os.Stat(path)
	if err != nil {
		fmt.Printf("Error: %s", err)
		return false, err
	}
	if info.IsDir() {
		return true, nil
	} else {
		return false, nil
	}
}

func synthetic_full_backup() {
	// Merging all distrubuted backups into the main one, see: https://www.nakivo.com/blog/what-is-synthetic-backup/
}
