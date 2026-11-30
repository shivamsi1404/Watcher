# Chapter 12 — Arguments

- **Argument**: a variable that gets declared when you run a script, based on what you type after the script name.
- Accessed as `$1`, `$2`, `$3`, ... → 1st argument, 2nd argument, 3rd argument, etc.

**Example:**
```bash
# script1
echo "$1 $2 $3"
```
```bash
./script1 alex war king
```
Output:
```
alex war king
```

- **Use case**: e.g. a backup script — instead of hardcoding one path, pass different paths as arguments so the same script can back up different locations.
- **`$#`**: gives the total count of arguments passed to the script.
- **Good to know**: shell lets you run a script without passing any arguments, but relying on that is bad practice — always check/handle arguments properly.
