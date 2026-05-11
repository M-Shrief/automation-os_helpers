## Updates & Upgrades
- Update mirror lists:
	- first backup mirror list: `$ sudo cp /etc/pacman.d/mirrorlist /etc/pacman.d/mirrorlist.backup`
	- update mirrorslist
		- for artix, use rankmirrors` from the `pacman-contrib` package:
			- `sudo pacman -S pacman-contrib`
			- get artix's mirrorlist, use https://wiki.artixlinux.org/Main/Mirrors#Mirrorlist: https://gitea.artixlinux.org/packages/artix-mirrorlist/src/branch/master/mirrorlist. copy them to `/etc/pacman.d/mirrorlist`
			- Generate a new mirror list sorted by connection speed: `sudo rankmirrors -v -n 0 /etc/pacman.d/mirrorlist.backup | sudo tee /etc/pacman.d/mirrorlist`
		- using reflector: (can't be used for artix)
			- dry run: ` $ reflector --verbose --ipv4 --protocol https --score 10 --sort rate`
			- actually update the mirrors, needs `sudo`: `$ sudo reflector --verbose --protocol https --sort rate --download-timeout 6 --save /etc/pacman.d/mirrorlist` or limit the number: `$ sudo reflector --verbose --protocol https --sort rate --latest 20 --download-timeout 6 --save /etc/pacman.d/mirrorlist`
			-  options:
				- verbose: Give a more detailed output, where possible.
				- ipv4: Select mirrors that support the IPv4 protocol.
				- protocol: Select mirrors that support the specified protocol, such as HTTP, HTTPS, or FTP.
				- score: Select a number of mirrors that have the best scores. Each mirror gets a score, with lower scores being better than higher scores. This is calculated from connection delay times, average connection duration, and the percentage of successfully completed test connections. Note that the “10” in the command line refers to how many best-scored mirrors we want returned. It doesn’t refer to the score itself.
	sort: Sorts the results. We have opted to sort by download rate. pacman tries the mirrors in the mirror list from top to bottom, until it finds one that is working, so it makes sense to have the fastest mirror first in the list. 
				-  country: Select the regions we wish to include mirrors from. You can use country codes or country names.
				- latest: We want to use the 20 most recently updated mirrors.
				- download-timeout: Sets the duration in seconds before Reflector considers a repository offline.
				- save: The file the results should be written to. The default location on Arch is "/etc/pacman.d/mirrorlist." 
		- using pacman-mirrors: (in manjaro)
			- update all: `$ sudo pacman-mirrors -c all`
			- only fastest 20: `$ sudo pacman-mirrors --fasttrack 20`
			- if you had `error: can't sync database` use: `$ sudo pacman-mirrors -f5 && sudo pacman -Syu`


- Download only Packages only first: Use `pacman -Syuw` to download all packages first. This command can be safely interrupted and restarted. It will reuse any partially downloaded files if the server supports HTTP range requests.
	- To force syncronization, use `-Syyu`
- Then install: Once all downloads are complete, run `pacman -Su` to install the packages
### dealing with pacman cache
The pacman package manager in Arch Linux and its derivatives stores downloaded packages in `/var/cache/pacman/pkg/` and does not automatically remove old or uninstalled versions, which can consume significant disk space over time. The recommended way to clean unused cache is by using the `paccache` utility from the `pacman-contrib` package, which safely removes outdated packages while preserving recent versions for potential downgrades. For aggressive cleanup, `pacman -Scc` can wipe the entire cache, but this removes rollback capability.
- Prerequisites
	- Root or sudo access
	- Install `pacman-contrib` if not already present: `sudo pacman -Sy pacman-contrib`

- Step-by-step instructions
	- To remove all cached versions except the **3 most recent** of each installed package (default and recommended): `sudo paccache -r`
	- To keep only **1 recent version** instead of 3: `sudo paccache -rk1`
	- To remove **all cached versions of uninstalled packages only**: `sudo paccache -ruk0`
	- To **preview** what would be deleted without making changes: `sudo paccache -dr`
	- To **completely clear the entire cache** (not recommended, removes rollback ability): `sudo pacman -Scc`

Combining both strategies ensures thorough cleanup: `sudo paccache -ruk0 && sudo paccache -rk1`  
This removes all uninstalled package caches and keeps only one version of installed ones.
## WIFI in aritx
Connecting to Wi-Fi on Artix Linux with the **OpenRC init system** requires using command-line tools since network management isn't automated by default.  The most reliable methods involve either **ConnMan** (common in live environments) or **wpa_supplicant + dhcpcd** for manual setup.  Ensure your wireless interface is unblocked and recognized before proceeding. 
- Tools
	- `ip` or `ifconfig` – to list and manage network interfaces
	- `rfkill` – to unblock wireless if soft/hard blocked
	- `connmanctl` – for ConnMan-based connection (simplest if available)
	- `wpa_supplicant` + `wpa_cli` – for WPA/WPA2 authentication
	- `dhcpcd` – to obtain an IP address via DHCP 

- Step-by-step instructions
	1. Switch to root: `su`
	2. Check available network interfaces:  `ip a`
	   Look for a wireless interface (commonly `wlan0`, `wlp2s0`, etc.). 
	3. Unblock Wi-Fi in case of RF-kill: `rfkill unblock wifi`
	4. **Option 1: Using ConnMan (if available)**  
	   - Install and enable ConnMan (if not already running):  
		 ```bash
		 pacman -S connman-openrc connman-gtk
		 rc-update add connmand
		 ```
	   - Start ConnMan CLI:  `connmanctl`
	   - Inside the interactive prompt:
		 ```
		 enable wifi
		 scan wifi
		 services
		 agent on
		 connect <wifi_service>
		 ```
		 Replace `<wifi_service>` with the appropriate identifier (e.g., `wifi_1234567890`).
	   - Exit with `quit`.

	5. **Option 2: Using wpa_supplicant (manual method)**  
	   - Create basic config:  
		 ```bash
		 mkdir -p /etc/wpa_supplicant
		 echo "ctrl_interface=/run/wpa_supplicant\nupdate_config=1" > /etc/wpa_supplicant/wpa_supplicant.conf
		 ```
	   - Start `wpa_supplicant` (replace `wlan0` with your interface):  
		 ```bash
		 wpa_supplicant -B -i wlan0 -c /etc/wpa_supplicant/wpa_supplicant.conf
		 ```
	   - Use `wpa_cli` to configure the network:  
		 ```bash
		 wpa_cli
		 ```
		 Then run:
		 ```
		 scan
		 scan_results
		 add_network
		 set_network 0 ssid "YourSSID"
		 set_network 0 psk "YourPassword"
		 enable_network 0
		 save_config
		 quit
		 ```
	   - Obtain IP address:  
		 ```bash
		 dhcpcd wlan0
		 ```
	6. Verify connection: `ping -c 4 google.com`

GUI for WIFI The most common and user-friendly option is to install **NetworkManager** with **network-manager-applet** (nm-applet), which provides a system tray GUI for managing wireless connections. 
	1. **Install NetworkManager and GUI components**:`sudo pacman -S networkmanager networkmanager-openrc network-manager-applet`
	2. **Enable the NetworkManager service**:`sudo rc-update add NetworkManager default`
	3. **Start the service**:`sudo rc-service NetworkManager start`
	4. **Launch the applet** (usually starts automatically with your desktop environment):`nm-applet &`
	   Add this command to your desktop environment’s autostart to run it at login. 
		> 💡 **Note**: If you previously used `connman`, disable it to avoid conflicts:
		> ```bash
		> sudo rc-service connmand stop
		> sudo rc-update del connmand
		> ```
After setup, you’ll see a network icon in your system tray to scan and connect to Wi-Fi networks graphically.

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
## OpenRC Init system
You're using OpenRC as your init system, which is a **dependency-based init system** commonly found in distributions like Gentoo, Alpine Linux, and Artix.  Unlike systemd, OpenRC does **not** use the `systemctl` command—this is why you're seeing "command not found." Instead, OpenRC uses its own set of commands for managing services and runlevels.  Below are the essential commands to help you manage your system effectively. 

- Step-by-step instructions
	- To **start a service**:  
	  `sudo rc-service <service-name> start`  
	  Example: `sudo rc-service apache2 start` 

	- To **stop a service**:  
	  `sudo rc-service <service-name> stop`

	- To **restart a service**:  
	  `sudo rc-service <service-name> restart`

	- To **check the status of a service**:  
	  `sudo rc-service <service-name> status`

	- To **enable a service at boot** (add to default runlevel):  
	  `sudo rc-update add <service-name> default` 

	- To **disable a service at boot**:  
	  `sudo rc-update del <service-name> default` 

	- To **list all available services and their status**:  
	  `sudo rc-status --all`

	- To **start all services in the default runlevel**:  
	  `sudo rc`

	- To **reboot the system** (use OpenRC's shutdown wrapper if using `openrc-init`):  
	  `sudo openrc-shutdown -r now`

	- To **halt the system**:  
	  `sudo openrc-shutdown -h now`
		> ⚠️ **Note**: If you're in a chroot or container environment, you may need to create the softlevel file to avoid OpenRC warnings:  
		> `touch /run/openrc/softlevel`

## Make numpad work as a mouse in Manjaro
1 - go to this path `cd /etc/X11/xorg.conf.d/`
2 - list the files in the directory with `ls` command, it will be something like "00-keyboard.conf" and its content will be something like:
"""txt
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