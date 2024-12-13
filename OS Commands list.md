## Update Mirrors lists:
```cmd
$ sudo pacman-mirrors --fasttrack 20 && sudo pacman -Syyu
```

## Remove Pacman database lock:
```cmd
$ sudo rm /var/lib/pacman/db.lck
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