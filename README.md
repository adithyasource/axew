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
