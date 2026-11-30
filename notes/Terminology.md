# Servers, Users, IP, Ports and Keys

## Analogy

A server is like a **building**.

- **IP address** = the building's street address
- **Port** = a specific door of the building (each door leads to a different service)
- **User** = a person with an account inside the building
- **Key** = the physical key that proves who you are

---

## 1. Server

A server is a computer that runs programs (services) and waits for other computers (clients) to connect to it.

- It can be a physical machine, a VPS in the cloud, or a VM on your own laptop.
- One server can run many services: web (HTTP), database, SSH, etc.
- Each service is a program listening for connections. For SSH, that program is `sshd`.

```bash
systemctl status sshd   # is the SSH service running on this server?
```

## 2. User

A user is an **account on the server**. It defines who you are and what you're allowed to do.

- `root` is the superuser and can do everything.
- Normal users (like `shivam`) have limited permissions, and can use `sudo` for admin tasks.
- Each user has their own home directory and their own `~/.ssh/authorized_keys`.

```bash
whoami             # current user
cat /etc/passwd    # list of users on the machine
```

> Users belong to a **server**, not to an IP. The same user name can exist on many servers as different accounts.

## 3. IP Address

An IP address identifies a machine on a network, so other computers know where to send data.

- `127.0.0.1` / `localhost` = your own machine
- `192.168.x.x` = private (local network) address
- Public IP = reachable from the internet

```bash
ip a            # see your IP addresses
hostname -I     # quick view
```

> One IP usually = one server (machine), but one server can have several IPs.

## 4. Port

An IP finds the machine; a **port** finds the **service** on that machine. Ports are numbers from 0 to 65535.

| Port | Service |
|------|---------|
| 22   | SSH     |
| 80   | HTTP    |
| 443  | HTTPS   |
| 3306 | MySQL   |

```bash
ss -tlnp        # which ports are listening, and which program owns them
```

SSH defaults to port 22. You can change it in `/etc/ssh/sshd_config`, but then every client must specify it.

## 5. Keys

An SSH key pair is how a user proves their identity **without a password**.

- **Private key**: stays on your machine, never shared.
- **Public key**: placed on the server inside that user's `~/.ssh/authorized_keys`.

The server checks that you hold the private key matching the public key it has. Besides user keys, the **server also has host keys** (`/etc/ssh/ssh_host_*`) so clients can verify they are talking to the real server.

---

## How They Relate

```
You (client)                               Server
┌────────────────┐                    ┌─────────────────────────┐
│ private key    │ ──── IP address ──▶│  machine                │
│ (id_ed25519)   │       finds the    │   └─ port 22 (sshd)     │
│                │       machine      │       └─ user "shivam"  │
│                │ ──── port ────────▶│           └─ authorized_keys
│                │       finds the    │              (public key)
└────────────────┘       service      └─────────────────────────┘
```

In one line:

**IP** finds the server → **port** finds the service → **user** says which account → **key** proves it's really you.

```bash
ssh -i ~/.ssh/mykey -p 22 shivam@192.168.1.10
#       └── key        └port  └user └── IP
```

### Same relationship in `~/.ssh/config`

```bash
Host myserver
    HostName 192.168.1.10      # IP address
    Port 22                    # port
    User shivam                # user
    IdentityFile ~/.ssh/mykey  # key
```

```bash
ssh myserver
```

## Key Relations Summary

| Relation | Meaning |
|----------|---------|
| Server ↔ IP | Server is reached through its IP |
| IP ↔ Port | One IP has many ports; each port is one service |
| Server ↔ User | Users are accounts that live on a server |
| User ↔ Key | A user's public keys are stored in `authorized_keys`; the private key is with the person |
| Server ↔ Host key | Proves the server's identity to clients (`known_hosts`) |
| One IP ↔ many users/keys | Many users, each with their own key, can log in to the same IP and port |