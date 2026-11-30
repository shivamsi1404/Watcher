# Chapter 7 — Storage, FHS, PATH & Permissions

- **Best practice**: don't run scripts from random locations (like Home) — keep them in a **centralized, standard directory** so all admins/users can access and run them without confusion.
- **FHS (Filesystem Hierarchy Standard)**: defines the purpose of every standard directory (`/bin`, `/etc`, `/usr`, `/var`, etc.) — same layout across all Linux distros, so admins always know where things live.
- **`/usr/local/`**: FHS-designated spot for **locally installed / custom programs** (not managed by the distro's package manager) — e.g. `/usr/local/bin` for locally built binaries.
- **No extensions needed**: Linux doesn't need `.exe`/`.sh` to run a file — what matters is the **executable permission bit** (`x`), not the filename.
- **`$PATH`**: an environment variable holding a **list of directories** (colon-separated); when you type a command, the shell searches each directory in `$PATH` in order until it finds a matching executable.
  ```bash
  echo $PATH
  # /usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
  ```
- **Add a new path** (temporary, current session only):
  ```bash
  export PATH=$PATH:/home/user/myscripts
  ```
  Make it permanent → add that line to `~/.bashrc` or `~/.profile`.
- **`chown`** — change file **owner/group**:
  ```bash
  chown user:group file.sh
  ```
- **`chmod`** — change file **permissions**:
  ```bash
  chmod +x file.sh        # add execute permission
  chmod 755 file.sh       # rwxr-xr-x
  ```
- **Permission string** `drwxrwxrwx` — read left to right:
  - 1st char: file type (`d`=directory, `-`=file, `l`=symlink)
  - next 3: **owner** perms (r/w/x)
  - next 3: **group** perms
  - last 3: **others** perms
  ```bash
  ls -l file.sh
  # -rwxr-xr-- 1 user group 120 Jan 1 12:00 file.sh
  # owner: rwx | group: r-x | others: r--
  ```

