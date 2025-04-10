## Permissions
- list files with permissions and owners:
```
$ ls -l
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
## Burn OS iso image
```
$ sudo dd bs=4M if=/path/to/manjaro.iso of=/dev/sd[drive letter] status=progress oflag=sync
```
## Updating Packages/Software
- If you want to update only the minimal set of packages required for the system to function, you can use:
```cmd
$ sudo pacman -Syyu base
```
- If you want to update the base packages and the development tools, you can use:
```cmd
$ sudo pacman -Syyu base dev
```
## Update Mirrors lists:
- all:
```
$ sudo pacman-mirrors -c all && sudo pacman -Syu
```
- limited:
```cmd
$ sudo pacman-mirrors --fasttrack 20 && sudo pacman -Syu
```
error: can't sync database:
```cmd
$ sudo pacman-mirrors -f5 && sudo pacman -Syu
```

## Remove Pacman database lock:
```cmd
$ sudo rm /var/lib/pacman/db.lck
```
## Packages
- Remove Orphane packages (not needed or required): 
```cmd
$ sudo pacman -Rs $(pacman -Qdtq)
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