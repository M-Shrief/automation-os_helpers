// automation for creating bash scripts containing rsync commands to preform the backup process.
// Notes:
// - We don;t run the commands ourselves in the same module, but we seperate bash generation from running it.
// 		As we use destructive options like --delete so we give ourselves the chance to second check the bash script before we run it. Also it helps us to iterate on the module faster and cleaner.
// - When preforming backup we use --delete option, but when preforming Synthetic Full Backup we don't use it. As some backups contain content that complete other collection in another backup.
// - We need to escape paths in .sh files, so we surround it with \" --> \"$path\", but in go modules - like os.Stat(path) we don't need to escape them.
// Methods to use the script:
// 1. put them backup .txt & .sh file in backup_sender's path, add content the content you want to .txt,
// 		use ctrl+c while selecting folder/files, the past them in .txt file, remove mount_point & backup_sender values from the paths,
// 		like /run/media/m-shrief/Storage125/Content/Engineering --> Content/Engineering
// 	 	then make sure you outlined General Vars correctly, and use your terminal to run the module: `$ go run main.go`
// 		then open the new backup.sh file, and make sure the output is correct for your goal, then run: `$ bash backup.sh`
// 2. put backup.txt & backup.sh in the backup_receiver, so it'll always be in the storage and update the module to get .txt from backup_receiver not the sender,
// 		then make to create the new .sh file in the receiver, so the source of truth will always be in the receiver itself.
// 3. make multiple .txt files in the module directory, each on of them is named after the receiver, use them to make .sh files with same name,
// 		so now you can have them all in the same place, and you can back these .txt & .sh files always and manage them easily.

package main

// import (
// 	"bufio"
// 	"fmt"
// 	"log"
// 	"os"
// 	"path/filepath"
// 	"strings"
// 	"sync"
// )

// // General
// var (
// 	mount_point     = "/run/media/m-shrief"
// 	backup_sender   = "Storage125"
// 	backup_receiver = "ExtStorage85"
// 	// ToDo: Place backup.sh & backup.txt in the in the receiver
// 	// backup_txt_path = fmt.Sprintf("\"%s/%s/backup.txt\"", mount_point, backup_receiver)
// 	// backup_sh_path  = fmt.Sprintf("\"%s/%s/backup.sh\"", mount_point, backup_receiver)
// 	not_synced_path = fmt.Sprintf("\"%s/%s/not-synced/\"", mount_point, backup_receiver)
// )

// // Rsync
// var (
// 	base_options = []string{
// 		"--verbose",
// 		"--archive",
// 		"--mkpath",
// 		// "--log-file=./logs.txt",
// 		"-P",
// 	}

// 	mirror_options = []string{
// 		"--delete",
// 		// "--backup",
// 		// "--backup-dir=" + not_synced_path,
// 	}

// 	file_options          = base_options
// 	dir_options           = append(base_options, mirror_options...)
// 	synthetic_full_option = base_options // IMPORTANT: used without --delete option
// )

// func main() {

// 	// Create or truncate the file
// 	sh_path := fmt.Sprintf("%s.sh", backup_receiver)
// 	file, err := os.Create(sh_path)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer file.Close()

// 	// Open the file in append mode, without overwriting old data
// 	// file, err := os.OpenFile(sh_path os.O_APPEND|os.O_WRONLY, 0644)
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }
// 	// defer file.Close()

// 	// Initiate the first line needed for the script
// 	_, err = fmt.Fprintf(file, "#!/bin/bash\n\n")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	write_rsync_commands(file, mount_point, backup_sender, backup_receiver, fmt.Sprintf("%s.txt", backup_receiver))

// 	//////////////////////////////////////////////////////////////////////
// 	// Another group of commands from different mount_point, backup_sender, .txt file or all.
// 	// // Seperation
// 	// _, err = fmt.Fprintf(file, "\n\n")
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }

// 	// write_rsync_commands(file, mount_point2, backup_sender2, backup_receiver, "backup2.txt")
// }

// func write_rsync_commands(file *os.File, mount_point, backup_sender, backup_receiver, backup_txt string) {
// 	backup_list := read_txt_file(backup_txt)
// 	var list_size int64
// 	for _, item := range backup_list {
// 		item_full_path := fmt.Sprintf("%s/%s/%s", mount_point, backup_sender, item)
// 		item_info, err := os.Stat(item_full_path)
// 		if err != nil {
// 			fmt.Printf("Error: %s\n", err)
// 			continue
// 		}

// 		line_elms := []string{"rsync"}
// 		var src, dest string

// 		if item_info.IsDir() {
// 			item = item + "/"
// 			line_elms = append(line_elms, dir_options...)
// 			dir_size, err := getDirSize(item_full_path)
// 			if err == nil {
// 				list_size += dir_size
// 			}
// 		} else {
// 			line_elms = append(line_elms, file_options...)
// 			list_size += item_info.Size()
// 		}

// 		src = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_sender, item)
// 		dest = fmt.Sprintf("\"%s/%s/%s\"", mount_point, backup_receiver, item)
// 		line_elms = append(line_elms, src, dest, "\n")

// 		line_to_write := strings.Join(line_elms, " ")
// 		// fmt.Println(item)
// 		_, err = file.WriteString(line_to_write)
// 		if err != nil {
// 			log.Fatal(err)
// 		}
// 	}

// 	fmt.Printf("Backup's size: %v GB\n", bytesToGB(list_size))
// }

// func read_txt_file(backup_txt string) []string {
// 	file, err := os.Open(backup_txt)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer file.Close()

// 	var lines []string
// 	scanner := bufio.NewScanner(file)
// 	for scanner.Scan() {
// 		line := strings.TrimSpace(scanner.Text()) // Remove leading/trailing whitespace
// 		if line == "" {                           // Skip empty lines
// 			continue
// 		}
// 		lines = append(lines, line)
// 	}
// 	if err := scanner.Err(); err != nil {
// 		log.Fatal(err)
// 	}

// 	// 'lines' is now a []string containing each line from the file, each line has an the command, args as on item each
// 	// fmt.Println(lines)
// 	return lines
// }

// func is_dir(mount_point, backup_sender, relative_path string) (result bool, err error) {
// 	path := fmt.Sprintf("%s/%s/%s", mount_point, backup_sender, relative_path)
// 	info, err := os.Stat(path)
// 	if err != nil {
// 		fmt.Printf("Error: %s", err)
// 		return false, err
// 	}
// 	if info.IsDir() {
// 		return true, nil
// 	} else {
// 		return false, nil
// 	}
// }

// func synthetic_full_backup() {
// 	// Merging all distrubuted backups into the main one, see: https://www.nakivo.com/blog/what-is-synthetic-backup/
// }

// // converts bytes to gigabytes (rounded)
// func bytesToGB(bytes int64) float64 {
// 	return float64(bytes) / (1024 * 1024 * 1024)
// }

// func getDirSize(path string) (int64, error) {
// 	var size int64
// 	var mu sync.Mutex

// 	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
// 		if err != nil {
// 			// Skip files/dirs we can't access
// 			return nil
// 		}
// 		if !info.IsDir() {
// 			mu.Lock()
// 			size += info.Size()
// 			mu.Unlock()
// 		}
// 		return nil
// 	})

// 	return size, err
// }
