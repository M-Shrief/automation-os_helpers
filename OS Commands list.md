## Updates & Upgrades
- Update mirror lists:
```
$ sudo pacman-mirrors -c all
```
or:
```cmd
$ sudo pacman-mirrors --fasttrack 20
```
- if you had `error: can't sync database` use:
```cmd
$ sudo pacman-mirrors -f5 && sudo pacman -Syu
```
- Download only Packages only first: Use `pacman -Syuw` to download all packages first. This command can be safely interrupted and restarted. It will reuse any partially downloaded files if the server supports HTTP range requests.

- Then install: Once all downloads are complete, run `pacman -Su` to install the packages
## Get info a package
info like dependencies, required by,...etc
```cmd
$ pamac info package_name
```
## Remove Pacman database lock:
```cmd
$ sudo rm /var/lib/pacman/db.lck
```
## Shutdown after $time
look at: https://www.cyberciti.biz/faq/howto-shutdown-linux/
check if shutdown command exists: `which shutdown`, if it does then the command is: `sudo shutdown -h time "message"`
- `shutdown -h now`
- after 10m `sudo shutdown -h +10 &`, the & to be able to use other commands with out canceling the past ones.
-  Shutdown at 3:00 pm (uses 24 hour clock syntx): `sudo shutdown -h 15:00`
- **To Cancel shutdown command**: `sudo shutdown -c`
- or you can use `poweroff` command: `sudo systemctl poweroff`
###
- XFCE config:
	- Check a value: `xfconf-query -c channel -p /property/path`
	- List all properties: `xfconf-query -c xfce4-power-manager -l`
	- List with values: `xfconf-query -c xfce4-power-manager -l -v`
	- Examples:
		- Setting the config to prevent the power manager to put the laptop into sleep when there's inactivity: `xfconf-query -c xfce4-power-manager -p /xfce4-power-manager/inactivity-on-ac -t int -s 0`
- Hardware information:
```
$ inxi -G
```
## Permissions
- list files with permissions and owners:
```
$ ls -la
```
- change owner:
```
$ sudo chown -R owner:owner filename
```
- change permissions:
```
$ sudo chmod {code} directory/filename
```
codes:
- 777: Gives full control (read, write, execute) to the owner, group, and others. This means anyone can read, write, and execute the file or directory.
- 770: Gives full control to the owner and group, but only read access to others. This means the owner and group can read, write, and execute the file or directory, but others can only read it.
- 750: Gives full control to the owner and read access to the group, but only read access to others. This means the owner can read, write, and execute the file or directory, the group can read it, but others can only read it.
## Power & Battery
If your Manjaro Xfce system is still going to sleep after inactivity despite your attempts to prevent it, the issue may stem from the power management settings not being applied correctly or other system components overriding them. The primary tool for managing this is `xfce4-power-manager`.
	- To disable sleep entirely, you can use the xfconf-query command to set the inactivity timers to zero. For example, to disable sleep when on AC power, run: `xfconf-query -c xfce4-power-manager -p /xfce4-power-manager/inactivity-sleep-mode-on-ac -t int -s 0` and `xfconf-query -c xfce4-power-manager -p /xfce4-power-manager/inactivity-on-ac -t int -s 0`
	- Alternatively, you can enable Presentation Mode, which prevents the system from suspending or hibernating. This can be done via the command line: `xfconf-query -c xfce4-power-manager -p /xfce4-power-manager/presentation-mode -t bool -s true`
	- After that check if every value was set in the right way: `xfconf-query -c xfce4-power-manager -l -v`
## GPU
GPU errors like: GPU proccess error, `not useable, goodbye`, error code=139, can't allocate/deallocate...etc --> is because the radeon gpu is old as stated from someone working with Vivaldi browser, so the GPU was blacklisted because the bugs related to it.
FIX is to pass this 3 options: `--disable-accelerated-video-decode --no-sandbox --disable-gpu-sandbox`
Links:
	- https://github.com/cypress-io/cypress/discussions/30527
	- https://forum.vivaldi.net/topic/107034/vivaldi-crashing-archlinux/2
	- https://bugs.launchpad.net/ubuntu/+source/glibc/+bug/1944468
	- https://wiki.archlinux.org/title/Chromium#Force_GPU_acceleration
	- undirectly related:
		- https://community.brave.com/t/hardware-accelerated-gpu-video-decoding-va-api-doesnt-work-with-chromium-90/248836/6
		- https://bbs.archlinux.org/viewtopic.php?id=275399
		- https://bbs.archlinux.org/viewtopic.php?id=244031

More:
- Disabling GPU-accelerated video decoding in Chromium Electron can have several consequences, both positive and negative (AI answer):
```
- Improved Performance on Older GPUs: For users with older or less powerful GPUs, disabling GPU-accelerated video decoding can improve performance and stability. This is because the CPU, which might be more capable, can handle the video decoding tasks more efficiently.
- Increased CPU Load: Disabling GPU-accelerated video decoding shifts the workload from the GPU to the CPU. This can lead to higher CPU usage, which might cause the system to become more sluggish, especially if the CPU is not powerful enough to handle the additional load.
- Reduced Battery Life: If you are using a laptop, disabling GPU-accelerated video decoding can result in faster battery drain. This is because the CPU generally consumes more power than the GPU when handling video decoding tasks.
- Potential Stability Issues: In some cases, hardware acceleration can cause Chrome or Electron applications to lag, freeze, or crash. Disabling GPU-accelerated video decoding can help mitigate these issues, leading to a more stable and reliable user experience.
- Compatibility with Specific Applications: Some applications, like Orchid Core VMS and Orchid Fusion VMS, rely on WebRTC for a full bandwidth experience. Disabling GPU-accelerated video decoding can allow users with fast CPUs to view more video streams simultaneously, improving the overall performance of these applications.
- Limited Functionality in Electron: There have been reports of issues where Electron, a framework used to build cross-platform desktop applications, does not use the same graphics driver as Chromium. This can lead to differences in performance and functionality when hardware acceleration is disabled [3].
By carefully considering these consequences, you can decide whether disabling GPU-accelerated video decoding is the right choice for your specific use case.
```

- for --disable-gpu-sandbox
```
Description: The --disable-gpu-sandbox flag specifically disables the GPU process sandbox. This sandbox isolates the GPU process to prevent it from accessing sensitive system resources.
Consequences:

- Reduced Security: Similar to --no-sandbox, disabling the GPU sandbox reduces the security of the browser. The GPU process can potentially access more system resources, making it a greater target for exploits.
- Performance and Stability: In some cases, disabling the GPU sandbox can improve performance or stability, especially if the sandbox is causing issues with hardware acceleration or specific GPU drivers. However, this is not a common scenario and should be used with caution.
```
- for --no-sandbox
```
Description: The --no-sandbox flag disables the Chromium sandbox, which is a security mechanism that isolates the browser's processes from the rest of the system. This can be useful in certain development or testing environments where the sandbox might cause issues.
Consequences:
- Reduced Security: Disabling the sandbox significantly reduces the security of the browser. The sandbox is designed to prevent malicious code from accessing or modifying system files and resources. Without it, the browser is more vulnerable to security threats
- Potential Stability Issues: In some cases, disabling the sandbox can lead to stability issues, as the sandbox helps manage process isolation and resource allocation.
```
## Burn OS iso image
```
$ sudo dd bs=4M if=/path/to/manjaro.iso of=/dev/sd[drive letter] status=progress oflag=sync
```
## Packages
- Remove Orphane packages (not needed or required):
	- list them: `pacman -Qdtq` 
	- copy what you going to delete: `sudo pacman -Rs packagename1 packagename2`
- Clear downloaded but not installed packages:
```cmd
$ sudo pacman -Sc -v
```
## Using Aria2 as default download utility

pacman:
```cmd
$ sudo nano /etc/pacman.conf
// Add after [option]
XferCommand = /usr/bin/aria2c --allow-overwrite=true --continue=true --file-allocation=none --log-level=error --max-tries=5 --max-file-not-found=5 --min-split-size=1M --max-connection-per-server=8 --max-concurrent-downloads=8 --split=8 --no-conf --remote-time=true --summary-interval=60 --timeout=5 --dir=/ --out %o %u
```

for installing from AUR, use Yay after modifing /etc/makepkg.conf to use aria2, you can find guides in the arch wiki.

## Adding a path for an installed software like deno for $PATH so that it works everytime we open the terminal.
```cmd
$ sudo ln -s ~/.deno/bin /usr/local/bin
```

## Update Package repository
```cmd
$ sudo pacman -Fy
```
## Make numpad work as a mouse in Manjaro
1 - go to this path `cd /etc/X11/xorg.conf.d/`
2 - list the files in the directory with `ls` command, it will be something like "00-keyboard.conf" and its content will be something like:
"""
# Read and parsed by systemd-localed. It's probably wise not to edit this file
# manually too freely.
Section "InputClass"
        Identifier "system-keyboard"
        MatchIsKeyboard "on"
        Option "XkbLayout" "us"
EndSection
"""
3 - Then add this Option before the `EndSection` keyword: `Option "XkbOptions" "keypad:pointerkeys"`
## Bluetooth
to restart the service:
```
$ sudo systemctl restart bluetoot
```
 if it didn't work
```
$ sudo modprobe -rv btusb
$ sudo modprobe -v btusb
$ sudo systemctl start bluetooth.service
```
enable on boot:
```
$ sudo systemctl enable bluetooth.service
```