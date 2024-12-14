Guides:
- take arguments inside `` not with it.

# yt-dlp

- list formats: `-F` , choose formats like: `-f 134+139` 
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
- Skip playlist meta data: `--no-write-playlist-metafiles`
- reverse download order: `--playlist-reverse`
- Embed subtitles: `--embed-subs`, add ` --sub-langs en` to choose languages to be downloaded, prefix with ` --sub-langs -en` to exclude.
examples:
- download a single video: `yt-dlp --write-description --embed-chapters --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -f 134+139`
- downloading from source that doesn't include ordering in their naming conventions:
	`yt-dlp --write-description --embed-chapters --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s].%(ext)s"`
- Download a playlist into a Creator's folder:
	`yt-dlp --write-description --embed-chapters --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(uploader)s/%(playlist)s/%(playlist_index)s - %(title)s [%(id)s].%(ext)s"`
- Split videos chapters:
	- `yt-dlp --write-description --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s]/00.%(ext)s" --split-chapters -o "chapter:%(upload_date>%Y-%m-%d)s, %(title)s [%(id)s]/%(section_number)s - %(section_title).200s.%(ext)s" -f ` main video named 00.%(ext)s
	- An example of installing Q&A series, which I split its chapters, waiting to see what to keep and what to delete: `yt-dlp -f 134+139 --write-description --external-downloader=aria2c --external-downloader-args '--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8' -o "%(upload_date>%Y-%m-%d)s, #%(playlist_index)s - [%(id)s].%(ext)s" --split-chapters -o "chapter:%(upload_date>%Y-%m-%d)s, Q&A %(playlist_index)s - %(section_title).100s [%(id)s].%(ext)s"`
	- Note: 
		- the second -o is for naming the chapter it self after proccessing.
		- and the videos are supposed to be called "Q&A #2"....etc.
# aria2 
- my default arguments for concurrent downloding: `--min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8` 
	- More performance, more resources: `--min-split-size=1M --max-connection-per-server=16 --max-concurrent-downloads=16 --split=16` 
- Select certain files from torrent: `--select-files file_name,file_name,...etc`
- From a file: `$ aria2c -i uris.txt`
- user agent (if we get 403 error): `-U "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"`
- Use `--continue` to skip already downloaded file and complete other ones.
# FFmpeg

- Compress mp3 audio to another bitrate: `ffmpeg -i input.mp3 -b:a 128k output.mp3`
	- choose different bitrate if you want: 96k,112k,128k,160k,192k,256k,320k
- Convert and comperss mp3 to m4a: `ffmpeg -i audio.mp3 -c:a aac audio.m4a`
- Convert mkv to mp4: `ffmpeg -i input.mkv -codec copy output.mp4`
- Extract audio
	`ffmpeg -i video.mp4 -map 0:a -acodec copy audio.m4a`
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
# Print Files structure into HTML file with links to files.

- Print files structure from the current file.
```cmd
$ tree -H . -o tree.html --dirsfirst -h --du
```
- Print certain file structure
```cmd
$ tree filename -H ./filename -o filename.html --dirsfirst -h --du
```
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

# Pandoc
- from ODT to MD, without text wrapping
```
$ pandoc filename.odt -o filename.md --wrap none
```
# DOM

- Sometimes in youtube, there's duplicate videos in multiple playlists so we need to filter them
	1 - get all videos from every playlist 
		```js
		$ let list = document.querySelectorAll("a#video-title")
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
- query every content video/audio link from soundcloud (or apple podcast, google pod...etc), then print the item.href for download in the windows console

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




