# Chapter 4 — Exit Codes

Used to check whether the last command was successful.

```bash
$ echo $?
```
`$?` holds the exit code of the last command.
- `0` → success
- non-zero → failure (different numbers can mean different errors)

This helps write scripts that self-handle errors.

## Gotcha with `$?`
```bash
if [ $? -eq 0 ]
then
    echo "$?"
    echo "command was successful"
else
    echo "$?"
    echo "command was unsuccessful"
fi

echo "$?"
```
The `echo "$?"` inside `then`/`else` still shows the exit code of the command **before** the `if`. But the `echo "$?"` after `fi` shows the exit code of the last `echo` command (inside then/else) — since that ran most recently.

> ⚠️ `$?` always refers to the *immediately preceding* command, so it changes every time a new command runs.

## Forced exit code
You can set your own exit code with `exit`:
```bash
echo "hey"
exit 3
```
Now `$?` after this script runs would be `3`.


