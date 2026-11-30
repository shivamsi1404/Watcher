# Chapter 11 — Scheduling Jobs

## 1. `at` — run a job once

- **Purpose**: run a script automatically at a chosen time/situation — e.g. update apps overnight or on weekends, without you being present.
- **Install**:
  ```bash
  sudo apt install at
  ```
- **Run a script at a given time**:
  ```bash
  at 15:01 -f ./script.sh
  ```
  (`-f` tells `at` which script file to run)
- **Run at a specific date + time**:
  ```bash
  at 15:01 09/20/2026 -f ./script.sh
  ```
- **`atq`**: shows the queue of all pending/upcoming jobs, each with a job number.
  ```bash
  atq
  ```
- **`atrm jobno`**: removes/cancels a scheduled job using its job number (from `atq`).
  ```bash
  atrm 3
  ```
- **Good to know**: `at` runs a job **only once**.

## 2. `cron` — run a job repeatedly

- **Purpose**: schedule a script to run multiple times on a recurring basis (unlike `at`, which is one-shot).
- **Edit your crontab**:
  ```bash
  crontab -e
  ```
- Each user has their **own** crontab — jobs run under that user's permissions.
- If you use `sudo`, you can edit **other users'** crontabs too (e.g. `sudo crontab -u username -e`).

### Syntax

```
min hour dayofmonth month dayofweek command-with-path
```

- `dayofweek`: `0` = Sunday, `1` = Monday, ... `6` = Saturday (`0` and `7` both mean Sunday).
- Use `*` in any field to mean "every" value for that field (e.g. `*` in the hour field = every hour).

**Example** — run a task every hour, every day:
```
* * * * * /path/to/script.sh
```

### Good practice

- Always write commands **with their full path** in a crontab entry.
- **Reason**: on some distros/devices, cron jobs may not inherit the same `PATH` environment variable as your interactive shell, so a bare command name might not be found.