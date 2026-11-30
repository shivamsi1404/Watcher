# Server

Command to print the full path of the `sshd` program:

```bash
which sshd
```

> Correction: it's `sshd`, not `ssdh`.

`sshd` means SSH daemon (the background program that runs the SSH server).

Nowadays everyone uses systemd, and

`systemctl` (the systemd tool) helps check and control the server.

```bash
systemctl status sshd    # checks whether the server is running or not
systemctl restart sshd   # restarts the server
systemctl stop sshd      # stops the server
systemctl start sshd     # starts the server again
```

If you stop the server, your current session keeps running, but once the session is terminated you'll lose access to the server and can't log in again.

> On Ubuntu/Debian the service name is usually `ssh` (`sshd` often works as an alias). Use `systemctl status ssh` if `sshd` isn't found.

Inside the `/etc/ssh/` directory you will find the host keys. They hold the server's identity (its fingerprint); without them we can't connect to the server.

```bash
ls /etc/ssh/ssh_host_*
sudo ssh-keygen -A   # generate any missing host keys
```

Every server should have different SSH host keys. (If you clone a VM, regenerate them.)

> Correction: it's *servers* that have unique host keys, not clients.

## 1. SSH Config File

There is an SSH config file (`/etc/ssh/ssh_config`, for the client). It is overridden when we create our own config file (`~/.ssh/config`), whose settings take priority.

Then there is the `sshd_config` file (`/etc/ssh/sshd_config`) that configures the server.

We need root access to make changes.

```bash
sudo nano /etc/ssh/sshd_config
```

It has the port number, listen address, and other settings like `PermitRootLogin`. It has all the server controls.

```bash
Port 22
ListenAddress 0.0.0.0
PermitRootLogin no
PasswordAuthentication no
```

There is also `PasswordAuthentication`, which can be set to `yes` or `no`.

After editing, check the config and restart the server for changes to apply:

```bash
sudo sshd -t                 # test config for errors
sudo systemctl restart sshd
```

If you change the port, then while logging in it will refuse the connection unless you specify the new port (also open it in the firewall, e.g. `sudo ufw allow 2222/tcp`).

Then you log in like:

```bash
ssh -p newport username@ip
```

```bash
ssh -p 2222 shivam@192.168.1.10
```

> Tip: keep your current session open while testing a new port or config, so you can fix mistakes if the new login fails. 