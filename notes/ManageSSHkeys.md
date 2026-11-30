# Manage SSH Keys

## 1. Multiple Keys

Keys exist in pairs: private and public.

There could be a bunch of SSH keys.

For example, a company provides a cloud server to multiple entities, and each org gets its own key for the server.

If we share one key with everyone, the chances of an attack increase.

## 2. Log in Using a Specific Key

There are multiple types of keys, like RSA / Ed25519. Choose one with:

```bash
ssh-keygen -t type
```

```bash
ssh-keygen -t ed25519
ssh-keygen -t rsa -b 4096   # RSA needs a bigger size (4096 bits)
```

You can add a comment to the key (default is username@machinename):

```bash
ssh-keygen -t type -C "comment"
```

> Correction: the comment flag is capital `-C`. Lowercase `-c` does something else.

```bash
ssh-keygen -t ed25519 -C "shivam@laptop" -f ~/.ssh/work_key
```

You can name the key anything, it doesn't matter.

This command logs you in to the server using a specific key:

```bash
ssh -i specifickeypathprivate user@host
```

```bash
ssh -i ~/.ssh/work_key root@192.168.1.10
```

To avoid typing `-i` every time, set a key per server in `~/.ssh/config`:

```bash
Host work-server
    HostName 192.168.1.10
    User root
    IdentityFile ~/.ssh/work_key
    IdentitiesOnly yes   # only offer this key, not every key you have
```

# SSH Agent

It allows you to add the key to memory (cache) to avoid entering the passphrase multiple times.

## 1. Start an Agent

```bash
eval "$(ssh-agent)"
```

It returns the PID of the agent (`Agent pid 1234`).

The agent runs on your **local machine**, so it stays alive until you close that shell/session or kill it, not when you disconnect from the server.

```bash
ssh-agent -k   # stop the agent
```

## 2. Add the Key

This adds the key to memory:

```bash
ssh-add pathtotheprivatekey
```

```bash
ssh-add ~/.ssh/work_key   # asks for the passphrase once
ssh-add -l                # list loaded keys
ssh-add -D                # remove all keys from the agent
```