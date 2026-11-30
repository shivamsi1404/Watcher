# Configuration

Rather than using

```bash
ssh root@ipaddress
```

we can put those details in a config file at `~/.ssh/config`, where we can name the server and give it a user and a port. That way we just need to

```bash
ssh servername
```

and we log in to the server.

```bash
# ~/.ssh/config
Host myserver            # the nickname you type
    HostName 192.168.1.10   # actual IP or domain
    User root
    Port 22
```

With this we can name multiple servers on the same IP (e.g. different users or ports), and log in to each from the same device. This is the most important use of the config file.

```bash
Host server-admin
    HostName 192.168.1.10
    User root
    Port 22

Host server-dev
    HostName 192.168.1.10
    User shivam
    Port 2222
```

```bash
ssh server-admin
ssh server-dev
```

## Useful extras

```bash
# use a specific private key for a host
IdentityFile ~/.ssh/id_ed25519

# make sure the file has safe permissions (SSH may ignore it otherwise)
chmod 600 ~/.ssh/config
```

The config also works with `scp` and `rsync`, e.g. `scp file.txt myserver:~/`.