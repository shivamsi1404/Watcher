# Chapter 8 — Data Streams

- **3 standard data streams**: `stdin` (0), `stdout` (1), `stderr` (2) — each is a numbered file descriptor Linux uses for I/O.
- **Standard Output (stdout, fd 1)**: normal, non-error output a command prints to the screen.
- **Standard Error (stderr, fd 2)**: error/diagnostic messages a command prints when something goes wrong.
- **Exit codes** decide success/failure — `0` = success (command's normal result = stdout); **any non-zero code (1–255) = failure/error** (not just "any other code" loosely — check with `$?`):
  ```bash
  ls /etc; echo $?     # 0 = success
  ls /no_such_dir; echo $? # non-zero = error
  ```
- **Redirection operators** (correcting: it's `1>`/`2>`, not "1" and "2" alone):
  - `1>` or just `>` → redirect **stdout** to a file (overwrite)
  - `2>` → redirect **stderr** to a file
  - `>>` → **append** instead of overwrite (works for stdout/stderr too)
  - `&>` → redirect **both** stdout and stderr to the same target
  ```bash
  ls /etc 1> out.log        # stdout only
  ls /fake 2> err.log       # stderr only
  ls /etc /fake &> both.log # both streams
  ls /etc >> out.log        # append
  ```
- **`/dev/null`**: a special "black hole" device — anything redirected there is **discarded permanently** (not stored, not recoverable), used to silence unwanted output:
  ```bash
  ls /fake 2> /dev/null   # hide error messages
  ```
- **Why useful in scripts**: redirecting streams lets you separate real output from errors, log errors for debugging, or suppress noise — improving error-handling.
- **Standard Input (stdin, fd 0)**: data fed **into** a command, either typed by the user or piped from another command:
  ```bash
  read name        # waits for user input (stdin)
  cat < file.txt    # file content becomes stdin
  echo "hello" | wc -l   # output of echo piped as stdin to wc
  ```
  