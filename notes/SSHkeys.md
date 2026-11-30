# SSH Keys

They give you better security and convenience while connecting to the server.

SSH keys allow us to connect to the server without any password, as a password would be much easier for a hacker to guess.

We can disable password authentication so that the guessing problem disappears.

```bash
# /etc/ssh/sshd_config (on the server)
PasswordAuthentication no
```

```bash
sudo systemctl restart ssh
```

> Test that key login works *before* disabling passwords, or you can lock yourself out.

We created a config file to bypass retyping the IP address, and now we are bypassing the password check, which is a standard security practice.

# Creating an SSH Key

1. Run `ssh-keygen`

```bash
ssh-keygen -t ed25519 -f ~/.ssh/keyname
```

It asks where to save the file; `/home/username/.ssh/keyname` is the default location.

We can create a passphrase, which is also a standard layer of security.

Note: never overwrite an existing SSH key.

It generates two files in the chosen path:

- `keyname` (**private key**)
- `keyname.pub` (**public key**)

Public key: it doesn't matter who sees or copies this. It doesn't allow access without the private key.

We must protect the private key.

Now, on the remote server where you need authorization, add the public key to the file `~/.ssh/authorized_keys` (note the exact name, with an "s"), one key per line.

```bash
mkdir -p ~/.ssh && chmod 700 ~/.ssh
echo "ssh-ed25519 AAAA... user@pc" >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
```

Now you can log in to that remote server from your machine without a password.

```bash
ssh -i ~/.ssh/keyname user@ipaddress
```

Or, add it to the config file so `ssh servername` just works:

```bash
Host myserver
    HostName 192.168.1.10
    User root
    IdentityFile ~/.ssh/keyname
```

# Sending a Key to Another Server

```bash
ssh-copy-id -i ~/.ssh/keyname.pub user@ipaddress
```

`-i` takes the path of the **public key** on your machine, and the target is `user@host` (not a file path). It adds the key to the server's `authorized_keys` automatically, so you don't need to paste it manually.