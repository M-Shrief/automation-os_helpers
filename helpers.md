Guides:
- take arguments inside `` not with it.

# Security
## ClamAV
ClamAV is a powerful open-source antivirus tool useful for scanning malware on Linux systems like Artix, which inherits much of its package management and system configuration from Arch Linux. Since Artix uses `pacman` as its package manager and supports systemd (or alternative init systems), installing and using ClamAV follows a process very similar to Arch Linux. **Ensure you update virus definitions regularly and run scans with appropriate permissions for effective protection**. 
- Prerequisites
	- Artix Linux system with OpenRC
	- Root or sudo access
	- `clamav` and `clamav-openrc` packages installed via `pacman` or AUR helper

- Step-by-step instructions
	- Install ClamAV and OpenRC init scripts:
	  ```bash
	  pacman -S clamav
	  pacman -S clamav-openrc  # Available in AUR or Artix repositories
	  ```
	- Update virus definitions manually first:
	  ```bash
	  freshclam
	  ```
	- Configure ClamAV by editing `/etc/clamav/clamd.conf` and `/etc/clamav/freshclam.conf`:
	  - Uncomment or set `User root` if scanning files outside user reach
	  - Ensure `PidFile`, `Socket`, and `Log` paths are correct (e.g., `/run/clamav/clamd.pid`)
	  - For TCP access, set `TCPSocket 3310` and `TCPAddr 127.0.0.1`
	- Make sure directories exist and have proper permissions:
	  ```bash
	  mkdir -p /run/clamav
	  chown clamav:clamav /run/clamav
	  touch /var/log/clamav/clamd.log /var/log/clamav/freshclam.log
	  chown clamav:clamav /var/log/clamav/*.log
	  ```
	- Enable and start services via OpenRC:
	  ```bash
	  rc-update add clamav-daemon default
	  rc-update add clamav-freshclam default
	  rc-service clamav-freshclam start
	  rc-service clamav-daemon start
	  ```
	- Test installation with the EICAR test file:
	  ```bash
	  curl https://secure.eicar.org/eicar.com.txt | clamscan -
	  ```
	  Output should include: `Eicar-Test-Signature FOUND`
	- Use `clamscan` for on-demand scans:
	  ```bash
	  clamscan -r /home/user/Documents
	  ```
	  Or use `clamdscan` if the daemon is running.


# Bash files
- multiple commands in a bash file, run it as `bash commands.sh`, file:
```sh
#!/bin/bash

command1

command2

command3
```

# yt-dlp
Sources: 
- Wiki: https://github.com/yt-dlp/yt-dlp/wiki
	- PO Token Guide: https://github.com/yt-dlp/yt-dlp/wiki/PO-Token-Guide#cases-where-a-po-token-is-required
- https://yt-dlp.memoryview.in/
How-To:
- simulate only: `-s`
- list formats: `-F` , choose formats like: `-f 134+139`
	- best video with 720p or less, and worst audio that's mp4 (like 134+233) `-f "bestvideo[height<=720]+worstaudio[ext=mp4]"`
	- different formates to fallout if the first ones is not available: `136/137/mp4/bestvideo,140/m4a/bestaudi`
	- Dubbed Content: instead of discovering every code before downloading we can use this: `-f 134+"wa[ext=webm][format_note*=original]"` so that it downloads the worst audo (wa) with webm extension so it's: 249/250/251, and we specify that we want the original audio withoud a dub. if you want a dubbed audio for the content use `[lanuage=en]` instead of format_note.
- Select final merged format: `--merge-output-format mp4`, you can chain it like `mp4/webm/mkv` but if want it to select only one format use only one.
- Sorting Formats by using the `-S S` option:
	- Download the smallest video available: `-S "+size,+br"`
	- Download the best video available with the largest resolution but no better than 360p: `-S "res:360"`, or the best video with the smallest resolution if there is no video under 360p
	- Download the video with smallest resolution no worse than 360p, or the video with the largest resolution available if there is no such video, preferring better codec and then larger total bitrate for the same resolution: `-S "+res:360,codec,br"`, 
	- Download the file that's no bigger than 50 MB: `"b[filesize<50M] / w"`, or the worst video (that also has audio) if there is no video under 50 MB
	- Download the closest in size to 50 MB: `-S "filesize~50M"`
- download current live: `--live-from-start`
- wait for a stream to happen, and specify minimum seconds between retries: `--wait-for-video MIN_SECONDS`
- Combined sorting and filtering:
	- smallest size: `-f best -S +size,+br,+res,+fps`
- save comments: `--write-comments`
- use file that contains links for downloads: `-a FilePath`
- control output form: 	-o, like:
	- `-o "%(playlist)s/%(playlist_index)s - %(title)s [%(id)s].%(ext)s"`
	- `-o "%(uploader)s/%(playlist)s/%(playlist_index)s - %(title)s [%(id)s].%(ext)s"`
	- `%(upload_date>%Y-%m-%d)s`, put at first to sort by date like `-o "%(upload_date>%Y-%m-%d)s, %(title) ...`
	- for playlist ordered by newest first: ` -o "%(uploader)s/%(playlist)s/%(playlist_count-autonumber)s - %(title)s.%(ext)s" --autonumber-start 0`
- Write video description to a $title.description file:  `--write-description` 
- download certain timestamps: `--download-sections "*00:6:02-00:6:22"` or if it's a named section youtube for example `--download-sections "section_name"`, to download more than one -> use the option more times
- Remove Unavailable playlists videos: `--compat-options no-youtube-unavailable-videos`
- Use aria2 as external downloader: `--external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8'`
- Do not download the video but write all: `--skip-download `
- embed chapters: `--embed-chapters` or split them: `--split-chapters`
- download specifics: use `--playlist-items {items}`, items can be:
	- `1,2,3` to download the first 3 videos
	- same as first but with range `1:3`
	- `1::2` step by 2 until the end, like 1,3,5,7,...etc
- Get a list of urls for the most popular videos from a channel, change `[:3]` for the number of videos you want: `yt-dlp --dump-json --flat-playlist "https://www.youtube.com/@LinusTechTips/videos?view=0&sort=p&flow=grid" | jq -s 'sort_by(-.view_count) | .[:3] | .[] | .url'`

- Skip playlist meta data: `--no-write-playlist-metafiles`
- reverse download order: `--playlist-reverse`
- Embed subtitles: `--embed-subs`, add `--sub-langs en` to choose languages to be downloaded, prefix with ` --sub-langs -en` to exclude.
- Embed thumbnail: `--embed-thumbnail`
- Write an internet shortcut file, depending on the current platform (.url, .webloc or .desktop). The URL may be cached by the OS: `--write-link`
- Extractors Args:
  - using po_token When I can't get all formats - use client:web_embedded - or because the video is age-restricted -- client: "web", also check "ios" if others doesn't work using the same po_token you got.:
	- First, I get a po token from an embedded video: `https://www.youtube.com/embed/OcVBRxNi2cg`,
	- open console.Network, filter by: `v1/player`,
	- in the request headers it'll have: `serviceIntegrityDimensions.poToken`,
	- then add: `--extractor-args "youtube:player-client=web_embedded;po_token=web_embedded+PO_TOKEN_VALUE_HERE"` 
examples:
- download a single video: `yt-dlp --write-description --embed-chapters --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s].%(ext)s" -f 134+139`
- Download a playlist into a Creator's folder:
	`yt-dlp --write-description --embed-chapters --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(uploader)s/%(playlist)s/%(playlist_index)s - %(title)s [%(id)s].%(ext)s"`
- Smallest size: `-f best -S +size,+br,+res,+fps`
- Split videos chapters:
	- `yt-dlp --write-description --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s]/00.%(ext)s" --split-chapters -o "chapter:%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s]/%(section_number)s - %(section_title).200s.%(ext)s" -f ` main video named 00.%(ext)s
	- An example of installing Q&A series, which I split its chapters, waiting to see what to keep and what to delete: `yt-dlp --write-description --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(upload_date>%Y-%m-%d)s, #%(playlist_index)s - [%(id)s].%(ext)s" --split-chapters -o "chapter:%(upload_date>%Y-%m-%d)s, Q&A %(playlist_index)s - %(section_title).100s [%(id)s].%(ext)s"`
	- Note: 

		- the second -o is for naming the chapter it self after proccessing.
		- and the videos are supposed to be called "Q&A #2"....etc.
# aria2 
- my default arguments for concurrent downloding: `--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8` 
	- More performance, more resources: `--min-split-size=1M --max-connection-per-server=16 --max-concurrent-downloads=16 --split=16` 
- Select certain files from torrent: `--select-files file_name,file_name,...etc`
- From a file: `$ aria2c -i uris.txt`
- user agent (if we get 403 error): `-U "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/68.0.3440.106 Safari/537.36"`
- Use `--continue` to skip already downloaded file and complete other ones.
- for SSL certiface error, you can skip the check if you want: `--check-certificate=false`
# FFmpeg
- Compress mp3 audio to another bitrate: `ffmpeg -i input.mp3 -b:a 128k output.mp3`
	- choose different bitrate if you want: 96k,112k,128k,160k,192k,256k,320k
- Convert and comperss mp3 to m4a: `ffmpeg -i audio.mp3 -c:a aac audio.m4a`
- Convert mkv to mp4: `ffmpeg -i input.mkv -codec copy output.mp4`
- Extract audio: `ffmpeg -i video.mp4 -map 0:a -acodec copy audio.m4a`
- Extract video without the auido: `ffmpeg -i input.mp4 -an -c:v copy output.mp4`
- Combine a video and an audio: `ffmpeg -i video.mp4 -i audio.m4a -c copy output.mp4`
- Combine audios/videos
	`ffmpeg -f concat -i 00.txt -c copy output.m4a`
	put file name in 00.txt, like this:
	```audio.txt
	file 'audio_1.m4a'
	file 'audio_2.m4a'
	file 'audio_3.m4a'
	file 'audio_4.m4a'
	```
- Clip video:
	`ffmpeg -i input.mp4 -ss 00:01:20 -to 00:02:45 -c copy output.mp4`
- for Videos which have AC3 audio, which doesn't work in the browser:
	- Extract AC3 audio: `ffmpeg -i video.mp4 -map 0:a -acodec copy audio.ac3`
	- Convert AC3 to MP3: `ffmpeg -i audio.ac3 -c:a libmp3lame audio.mp3`
	- add the new audio to video: `ffmpeg -i video.mp4 -i audio.mp3 -c:v copy -c:a aac -map 0:v -map 1:a new-video.mp4`
- Add subtitle:
	- .ass subtitles: `ffmpeg -i video.mp4 -vf ass=subtitle.ass output.mp4`
# Tar files - Compression
Examples:
- 1: tar (create uncompressed archive) all files and directories in the current working directory recursively into an uncompressed tarball:
`tar cvf filename.tar *`

- 2: Untar (extract uncompressed archive) all files and directories in an uncompressed tarball recursively into the current working directory
`tar xvf filename.tar`

- 3: tar (create gzipped archive) all files and directories in the current working directory recursively into a tarball compressed with gzip
`tar cvzf filename.tar.gz *`

- 4: Untar (extract gzipped archive) all files and directories in a tarball compressed with gzip recursively into the current working directory
`tar xvf filename.tar.gz` # Note: same options as 2 above

- 5: tar (create bzip2'ed archive) all files and directories in the current working directory recursively into a tarball compressed with bzip2
`tar cvjf filename.tar.bz2 *` # Note: little 'j' in options

- 6: Untar (extract bzip2'ed archive) all files and directories in an tarball compressed with bzip2 recursively into the current working directory
`tar xvf filename.tar.bz2` # Note: same options as 2 and 4 above

- 7: tar (create xz'ed archive) all files and directories in the current working directory recursively into a tarball compressed with xz
`tar cvJf filename.tar.xz *` # Note: capital 'J' in options

- 8: Untar (extract xz'ed archive) all files and directories in an tarball compressed with xz recursively into the current working directory
`tar xvf filename.tar.xz` # Note: same options as 2, 4, and 6 above

Options:
    -c, --create
          create a new archive

    -x, --extract, --get
          extract files from an archive

    -v, --verbose
          verbosely list files processed

    -z, --gzip
          filter the archive through gzip

    -j, --bzip2
          filter the archive through bzip2

    -J, --xz
          filter the archive through xz

    -f, --file=ARCHIVE
          use archive file or device ARCHIVE
# Tree
- Print files structure from the current file.
```cmd
$ tree -H . -o tree.html --dirsfirst -h --du
```
- Print certain file structure
```cmd
$ tree filename -H ./filename -o filename.html --dirsfirst -h --du
```
- Sorting by size:
	- Sort by Size (Descending Order - Largest First): `tree -sh | sort -hr -k 2`
	- Sort by Size (Ascending Order - Smallest First): `tree -sh | sort -h -k 2`
# Httrack
- Multiple Connections: `--stay-on-same-domain --keep-links=0 −−max−rate=409600  --connection-per-second=4 --sockets=8 −−keep−alive -v`
- Mirror certain page: `--mirror --robots=0 --ext-depth=0 --depth=1 --near --stay-on-same-address --keep-links=0 --verbose`
	using `--near` parameter to also get files linked inside downloaded page.
- select what to download by + or -,
	like:
	`httrack https://atomicobject.com \
	   -atomicobject.com/assets/* \
	   +atomicobject.com/*.css \
	   +atomicobject.com/*.js \
	   -atomicobject.com/documents/* \
	   -atomicobject.com/uploadedImages/* \
	   --path "~/httrack-copies/atomicobject/" \
	   --verbose \`
	A rule preceded by a plus (+) sign indicates something we do want to download, and the opposite with -.
- Continue: `httrack --continue --path example.org`
- Update: `httrack --update --path article-x`
- External depth `--ext-depth=0`

# Wget
Examples:
- From Archivebox's issues: https://github.com/ArchiveBox/ArchiveBox/issues/191#issuecomment-475834386
	```cmd
	$ wget --server-response \
	     --verbose \
	     --mirror\
	     --adjust-extension \
	     --convert-links \
	     --force-directories \
	     --backup-converted \
	     --compression=auto \
	     -e robots=off \
	     --restrict-file-names=unix \
	     --timeout=60 \
	     --warc-file=warc \
	     --page-requisites \
	     --no-check-certificate \
	     --no-hsts \
	     --recursive \
	     --warc-file=$(date +%s) \
	     --user-agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/73.0.3683.75 Safari/537.36" \
	     https://example.com
	```
	Note: you can remove `--mirror` and use `--span-hosts --no-parent --level={n}` set n is depth level
- From Leo (Brave's AI):
	- Mirror a wesbite:
		- `wget --mirror --page-requisites --convert-links --adjust-extension --compression=auto --reject-regex "/search|/rss" --no-check-certificate --user-agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/68.0.3440.106 Safari/537.36" <website-url>`
 		- for a substack: `wget --mirror --convert-links --page-requisites --span-hosts --no-parent --adjust-extension --random-wait --wait=2 --user-agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36" --span-hosts --domains=substack.com,www.substack.com,substackcdn.com --reject-regex ".js|.jcs" -e robots=off https://yourpublication.substack.com ` 

	- to resume we add `-c` and `-N`: `wget -N -c --mirror --page-requisites --convert-links --adjust-extension --compression=auto --reject-regex "/search|/rss" --no-check-certificate --user-agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/68.0.3440.106 Safari/537.36" -e robots=off <website-url>`	
Explanatory notes for options:
- `--mirror` This option tells wget to recursively download a website, including all files and subdirectories, as if it were a mirror.
It's equivalent to using the `-r` option, but `--mirror `is more explicit. 
- `--page-requisites`: This option makes wget download all the necessary files to display a complete webpage, including: Images,CSS files,JavaScript files and Other resources. the shorthand is `-p`.
- `--convert-links`: This option converts links on the downloaded pages to be relative to the local files, rather than the original URL. This is useful for creating a local copy of a website that can be browsed offline. the shorthand: `-k` converts links to make them suitable for local viewing.
- `--adjust-extension`: This option adds a file extension to the downloaded file if it doesn't already have one. For example, if the file is named "image", wget will rename it to "image.jpg" if it can determine the file type. `-A` specifies the file types to download.
- `--wait=seconds` Wait the specified number of seconds between the retrievals.  Use of this option is recommended, as it lightens the server load by making the requests less frequent.  Instead of in seconds, the time can be specified in minutes using the "m" suffix, in hours using "h" suffix, or in days using "d" suffix.
- Use `--span-hosts` to get other asset which is used in the website - like images from a cdn - but use `--domains=domain1,domain2` to limit websites you'll get assets from.
- `--compression=auto`: This option tells wget to automatically detect the compression type of the file and decompress it if necessary. This can be useful for downloading compressed files like ZIP or gzip archives.
- `--no-check-certificate`: This option disables SSL certificate verification, allowing wget to connect to a server even if its certificate is invalid or untrusted.
- ignore robot.txt: `-e robots=off`
- `-nc`: This option tells wget to not download a file if it already exists. If the file is newer than the local copy, it will be overwritten.
- `-l inf`: This option sets the maximum recursion depth to infinity (inf). This means that wget will continue to download files until it reaches the maximum depth specified by the server or a file system limit. you can use it like `-l 5`...etc
- `--no-remove-listing`: This option tells wget not to remove the index files (index.html or index.htm) created in the download directory. This can be useful if you want to keep a record of the files downloaded.
- `-K` keeps the file timestamp.
- `-c` option if you want to resume the download from the exact point where it was interrupted.
- `-N` option if you want to check the file's timestamp and resume the download if necessary. Note that the `-N` option will only work if you're resuming a recursive 
download that was interrupted by a Ctrl+C signal. If you're resuming a download that was interrupted by a network error or a file system error, you may need to use the `-c` option alone.
- `-i` read urls from a file
- `--reject-regex` like `--reject-regex=.pdf$ http://example.com/` reject all pdf files or `--reject-regex "/search|/rss"` reject all links with this values  Make sure you reject share-links like facebook,linkedin...etc

- `--accept-regex` is the opposite of the above.
# Pandoc
- from ODT to MD, without text wrapping
```
$ pandoc filename.odt -o filename.md --wrap none
```
# RSS
- Youtube:
	- Channel RSS
		1 - get the channel_id from it's html page -> share channel -> copy channel's id
		2 - then navigate to `https://www.youtube.com/feeds/videos.xml?channel_id={id}`
	- Playlist RSS: get playlist id from its link, and then navigate to `https://www.youtube.com/feeds/videos.xml?playlist_id={playlist-id}`

- For Substack, add /feed after the stack's url, like `https://tphuang.substack.com/` --> `https://tphuang.substack.com/feed`
- Twitter/X.com from nitter: https://nitter.net/{username: like elonmusk}/rss
- Soundcloud, get user_id and use: `https://feeds.soundcloud.com/users/soundcloud:users:${id}/sounds.rss`, you can find the user_id when clicking the `station` button. 

# Backup with rsync, cp or cpx
- rsync (main): 
- - Notes:
	- base command `$ rsync --verbose --archive -P --mkpath /path/source/ path/destination/new_source/`
	- **never** use `--delete` without `--backup` & `--backup-dir` because of the danger of losing data without getting them back. and use `--dry-run` as test before doing it. and make sure you specify the trailing slash after `/$source/` and putting a slash after destination `dest/$new/` and never use the parent dir as a destination without specifying $new as it will delete everything other than the new data.
- - Options:
	- `-v`, `--verbose`: Provides detailed output, listing the files as they are being transferred.
	- `--archive`, `-a`, archive mode, equivalent to `-rlptgoD`. This option tells Rsync to sync directories recursively, transfer special and block devices, preserve symbolic links, modification times, groups, ownership, and permissions.
	- Use the `--backup` flag with rsync when you want to preserve old versions of files that are being updated or deleted during synchronization. This is particularly useful for creating safe backups where accidental changes or deletions are reversible. example: `$ rsync -avh --backup --backup-dir="/path/dest/not-synced" /path/source/ path/destination/new_source/`
	- `-P`, equivalent to `--partial --progress`. When this option is used, Rsync shows a progress bar during the transfer and keeps the partially transferred files. It is useful when transferring large files over slow or unstable network connections.
	- `--delete` option, used to keep two directories truly in sync, it’s necessary to delete files from the destination directory if they are removed from the source. By default, rsync does not delete anything from the destination directory.	
	- `--dry-run` option (or its alias, -n). A dry run simulates the transfer and reports which files would be created, updated, or deleted.
	- `--compress`, `-z`. This option forces Rsync to compress the data as it is sent to the destination machine. Use this option only if the connection to the remote machine is slow.
	- `--quiet`, `-q`. Use this option if you want to suppress non-error messages.
	- `--exclude` & `--include`, example: `$ rsync -av --exclude='*.tmp' --exclude='*.log' --exclude='dist/' source_directory/ destination_directory/`
- - Errors:
	- Common Issue: “An extra, unwanted directory was created on my destination.”, You tried to copy the contents of your source directory into backups, but you ended up with an extra folder, like backups/source/. Troubleshooting Steps:
		- This is almost always caused by a missing trailing slash on the source path.
		- The Problem: Your command was likely `rsync -a source backups`. Without a trailing slash, rsync is designed to copy the source directory itself.
		- The Solution: Add a trailing slash to the source path to copy only its contents. The correct command is rsync -a source/ backups.
		- Best Practice: Master the Trailing Slash (/): Understanding the trailing slash is fundamental. Always double-check your source path: use `source/` to copy contents and `source` to copy the directory itself.

- cp (copy command)
	- `cp --recursive --update=none --verbose dir new_path/`
# Podman
## Using local images
Yes, if you have manually downloaded a container image as a tarball (e.g., using `docker save` or `podman save`), you can load it into Podman and run it. **Podman supports loading images from archives in formats like `docker-archive` or `oci-archive`**, allowing you to use pre-downloaded images without pulling them from a registry. 

- Prerequisites
	- Podman installed on your system.
	- A container image saved as a tar archive (e.g., `image.tar`).
	- Sufficient permissions to load the image (rootless mode usually works fine). 
- Step-by-step instructions
	- Save the image archive to a known location (e.g., `~/images/my-image.tar`).
	- Load the image into Podman using the `podman load` command:
	  ```
	  podman load -i ~/images/my-image.tar
	  ```
	  This restores the image into Podman’s local storage.
	- Verify the image is available:
	  ```
	  podman images
	  ```
	  You should see the loaded image listed.
	- Run a container from the image:
	  ```
	  podman run <image-name-or-id>
	  ```
	  Replace `<image-name-or-id>` with the actual name or ID shown in the `podman images` output. 

	Alternatively, if the archive uses OCI format, you can directly run from it using:
	```
	podman run oci-archive:/path/to/image.tar
	```
	This skips the need to load the image first.
## Extract podman images into .rar
Podman does **not** download images as `.rar` files.  When you pull an image with Podman, it is stored in its internal storage (e.g., `~/.local/share/containers/storage/` for rootless users) in a layered format using **OverlayFS or other storage drivers**, not as a single archive file like `.tar` or `.rar`. However, you can:
- **Export** a pulled image to a `.tar` file using:
  ```bash
  podman save -o myimage.tar <image-name>
  ```
  This creates a standard `.tar` archive (not `.rar`), which you can extract using tools like `tar` or `7-Zip`. 

- **Extract the contents** of an image (i.e., its filesystem) by:
  1. Creating a container:
     ```bash
     podman create <image-name>
     ```
  2. Copying files out:
     ```bash
     podman cp <container-id>:/path/in/image /host/path
     ```
## How to download images locally
 Using `skopeo` (Recommended) `skopeo` is a powerful tool that can copy container images from Docker Hub and save them to a local directory or archive. 
1. Install `skopeo` (on Ubuntu/Debian):
   ```bash
   sudo apt-get install skopeo
   ```
2. Download and save an image (e.g., `ubuntu:latest`) to a directory:
   ```bash
   skopeo copy docker://ubuntu:latest dir:ubuntu_image
   ```
3. Optionally, package it into a tar archive for portability:
   ```bash
   tar -cvf ubuntu_image.tar -C ubuntu_image .
   ```

You can later load this with Podman:
```bash
podman load -i ubuntu_image.tar
```
# DOM
- Miniflux
	- get urls for feed's entries:
		```js
		$ let list = document.querySelectorAll(".item-meta-icons-external-url a")
		$ for (const v of list) {
		    console.log(v.href)
		  }
		```
- Sometimes in youtube, there's duplicate videos in multiple playlists so we need to filter them
	1 - get all videos from every playlist 
		```js
		$ let list = document.querySelectorAll("#video-title")
		$ for (const v of list) {
		    console.log(`${v.title}: ${v.href.slice(0,43)}`)
		  } 
		```
- get every youtube vidoe from a @channel/videos, which includes a certain word like 'Episode':
```in the browser's console
	for (const v of document.querySelectorAll("#video-title-link")) {
	  if (v.textContent.includes("Episode")) {
	    console.log(v.textContent + "\n" + v.href)
	  }
	} 
```
- Get all playlists for a youtube channel in their `@channel/playlists` page, make sure to refresh the page before use and scroll down to the bottom to get all:
```
$ let count = 1
$ let list = document.querySelectorAll(".yt-lockup-metadata-view-model-wiz__title")
$ for (const v of list) {
	console.log(count + ", " + v.text + ": https://www.youtube.com/playlist?" + v.href.slice(44))
	count++
  }
$ list = document.querySelectorAll("ytd-grid-playlist-renderer a#video-title")
$ for (const v of list) {
	console.log(count + ", " + v.text + ": https://www.youtube.com/playlist?" + v.href.slice(44))
	count++
  }
``` 

- Query every content video/audio link from soundcloud (or apple podcast, google pod...etc), then print the item.href for download in the windows console

```js
$ var list = document.querySelectorAll(".soundTitle__title") // that's for soundcloud, you need to use the correct selector for different websites
 
$ for(let item of list) { // print the links for download
     if(item.href.search("natsec") == -1) { // don't print content that have a specified word in its title
        console.log(item.href) // print href into console for copying
     }
  } 
```

- Get the order number of an item in an unnumbered playlist:
```js
$ list =  document.querySelectorAll(".itemtitle") # getting the head of the item for instance
$ let id = 1 # counter
# Print the item title, with order number before it.
$ for(let i of list) {
    console.log(id + ' - ' + i.innerText)
    id++
}

```
# Web Browsers

- **Blocking** use the .txt file existing this folder, or copy them directly from here. and add them to `myfilters` to ban YouTube's shorts & Facebook's reels:
	```txt
	youtube.com##a[href*="/shorts/"]
	youtube.com##[is-shorts]
	youtube.com##yt-chip-cloud-chip-renderer:has(a[href*="/shorts/"])
	youtube.com##ytd-reel-shelf-renderer
	youtube.com##ytd-thumbnail-overlay-time-status-renderer[overlay-style="SHORTS"]
	youtube.com###guide [title="Shorts"]
	youtube.com##.ytd-mini-guide-entry-renderer[title="Shorts"]
	youtube.com##.ytd-mini-guide-entry-renderer[aria-label="Shorts"]

	youtube.com##.pivot-shorts
	youtube.com##ytm-reel-shelf-renderer
	youtube.com##ytm-search ytm-video-with-context-renderer [data-style="SHORTS"]

	youtube.com##ytd-browse[page-subtype="subscriptions"] ytd-grid-video-renderer [overlay-style="SHORTS"]
	youtube.com##ytd-browse[page-subtype="subscriptions"] ytd-video-renderer [overlay-style="SHORTS"]
	youtube.com##ytd-browse[page-subtype="subscriptions"] ytd-rich-item-renderer [overlay-style="SHORTS"]

	youtube.com##yt-tab-shape[tab-title="Shorts"]
	youtube.com##ytd-browse[page-subtype="history"] ytd-reel-shelf-renderer

	facebook.com##:is([aria-posinset],[aria-describedby]:not([aria-posinset])) [href="/reel/?s=ifu_see_more"]:upward([aria-posinset],[aria-describedby]:not([aria-posinset]))   
	facebook.com##div[role="tablist"]:has-text(Stories):has-text(Reels):has-text(Rooms):upward(4)
	```

- Highlight text in a webpage using `#:~:text=`, see it's guide: https://web.dev/articles/text-fragments, examples:
	- https://www.tomshardware.com/tech-industry/researchers-develop-ground-penetrating-wireless-communications-tech-with-100m-range-magnetic-induction-based-method-could-help-reach-those-trapped-or-lost-underground#:~:text=The%20test%20equipment,radio%20signals%20effectively
	- https://wiki.manjaro.org/index.php/Configure_Graphics_Cards#:~:text=SET%20LAUNCH
