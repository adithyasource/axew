# axew
web based terminal dashboard

runs commands you define in `axew.yaml` like
```yaml
tick_interval: 3

commands:
  - name: Kernel
    cmd: uname -r
    mode: static

  - name: Top
    cmd: top -b -n 1

  - name: Memory
    cmd: free -h
    mode: static
```
and displays them on :8080

made as an alternative to [glances](https://github.com/nicolargo/glances) and my own shell scripts that i had to run by ssh'ing into the server. this seems much simpler. uses like 20mb of ram with my config and rarely uses more than 0.5% of the cpu

> ⚠️ currently in 0.0.X, basically nothing works properly. put together very quickly for monitoring [akina](https://github.com/adithyasource/akina)


## setup as openrc service on alpine
```sh
doas vim /etc/init.d/axew
```

```sh
#!/sbin/openrc-run

name="axew dash"
command="/home/akina/axew"
directory="/home/akina"
command_background="yes"
pidfile="/run/${RC_SVCNAME}.pid"

depend() {
    need net
}
```

```sh
doas chmod +x /etc/init.d/axew
```

```sh
doas rc-update add axew default
```

```sh
doas rc-service axew start
```


## example view
<img width="1440" height="1050" alt="image" src="https://github.com/user-attachments/assets/bb635bc2-4cac-480d-af4e-fd7ef88bad38" />

```yaml
tick_interval: 3

commands:
  - name: kernel
    cmd: (source /etc/os-release; echo "$PRETTY_NAME")
    mode: static

  - name: date
    cmd: date

  - name: vmstat
    cmd: vmstat 1 2 -S M | awk 'NR<=2 || NR==4'

  - name: disk usage
    cmd: df -h /
    mode: static

  - name: sensors
    cmd: >
      sensors | awk '/Package id 0:|Core 0:|Core 1:|Exhaust/ {print}'

  - name: network stats
    cmd: >
      (cat /proc/net/dev; sleep 1; cat /proc/net/dev) | grep "eth0:" | awk 'NR==1{rx1=$2;tx1=$10} NR==2{printf "RX: %.2f MB/s, TX: %.2f MB/s\n", ($2-rx1)/1024/1024, ($10-tx1)/1024/1024}'

  - name: system usage cpu
    cmd: >
      ps -eo comm,%cpu --sort=-%cpu | head -6

  - name: docker
    cmd: docker stats --no-stream

  - name: sys uptime
    cmd: tuptime | grep "System uptime"
    mode: static
```
