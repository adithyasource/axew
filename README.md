# axew
<table>
    <tbody>
        <tr>
            <td><a href="https://hub.docker.com/r/adithyasrc/axew">adithyasrc/axew</a></td>
            <td>web based terminal dashboard</td>
        </tr>
    </tbody>
</table>

runs commands you define in `config.yaml` like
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
and displays them on a web server

made as an alternative to [glances](https://github.com/nicolargo/glances) and my own shell scripts that i had to run by ssh'ing into the server. this seems much simpler. very lightweight and uses the docker hosts binaries so you're free to run whatever commands that are installed

> ⚠️ currently in 0.0.X, so expect bugs / incompatability. put together very quickly for monitoring [akina](https://github.com/adithyasource/akina). if someone ends up using this, i'm open to improving support! leave your suggestions or issues in the issues tab :)


## example docker compose
```yaml
services:
  axew:
    image: axew:latest
    container_name: axew
    pid: host
    privileged: true
    ports:
      - 8080:8080
    volumes:
      - ./config.yaml:/app/config.yaml:ro
    restart: unless-stopped
```

## how i've set it up
[config.yaml in my server's config files](https://github.com/adithyasource/akina/blob/main/configs/axew/config.yaml)


<img width="972" height="641" alt="image" src="https://github.com/user-attachments/assets/a49da622-f0ea-448e-9b1f-27aae4744687" />
