# OpenSSH

It is a remote management tool that gives you access to run commands on other devices.

With it we can command all the devices connected from our home.

It's found in almost every Linux distro.

Made by OpenBSD.

It's the standard for remote access tools.

```bash
ssh user@host            # basic syntax
ssh -p 2222 user@host    # custom port
```

# Connection to a Server

Rather than buying a remote server / virtual private server, I created an SSH server locally.

Step one: start the server locally or remotely.

```bash
# one-time setup of the SSH server (Ubuntu/WSL)
sudo apt install openssh-server
sudo systemctl start ssh
sudo systemctl status ssh
```

- Locally: `ssh localhost` (or `ssh username@localhost`)
- Remotely: `ssh root@ipaddress`

> Correction: `sudo localhost` / `sudo root@ipaddress` is not valid. The command is `ssh`, not `sudo`.

Now you are logged in to the server.

## known_hosts

`~/.ssh/known_hosts` is a file that stores the identity fingerprints of SSH servers you've connected to before.

For example, when you connect to a VPS for the first time using SSH:

1. SSH asks you to verify the server's authenticity.
2. After you accept, its host key is saved in `known_hosts`.
3. On future connections, SSH checks that the server's key matches the saved key.

Removing this file will make the server an unknown host again, and you need to re-verify it (the server's identity, not yours).

```bash
ssh-keygen -R ipaddress   # remove just one host instead of deleting the whole file
```

If the key changes, SSH warns `WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!`. This could mean a reinstalled server or a possible man-in-the-middle attack.

## /var/log/auth.log

`/var/log/auth.log` stores authentication and authorization events on Debian/Ubuntu systems. (On RHEL/CentOS/Fedora the equivalent is `/var/log/secure`.)

What is it used for?

- SSH logins: See successful and failed SSH login attempts.
- Password authentication: Track incorrect passwords and authentication failures.
- Sudo usage: Inspect when users attempt to run commands with elevated privileges.
- Security monitoring: Identify suspicious login attempts or repeated failures.

```bash
sudo tail -f /var/log/auth.log                 # watch live
sudo grep "Failed password" /var/log/auth.log  # failed logins
sudo grep "sshd" /var/log/auth.log             # all SSH events
```