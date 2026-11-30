# Chapter 1 — Variables

## Declaring a variable

```bash
variable_name=variable_content
```

**No spaces around the `=` sign** — `variable_name = variable_content` will throw an error.

## Accessing a variable

```bash
$ echo $variable_name
variable_content

$ echo variable_name
variable_name
```

You need the `$` to dereference a variable (i.e., fetch its value). Without it, bash just treats it as a plain string.

If you declare a variable without assigning it a value, calling it returns nothing (empty output).

## Persistence

Variables declared directly in the terminal **don't persist** — they're lost once you log out or close the shell. To make them available every time, put the declaration in a script (or a shell config file like `.bashrc` for something that loads automatically every session).

> ⚠️ **Correction:** Just running a script doesn't redeclare the variable *for your terminal* either — a script normally executes in its own subshell, so variables set inside it disappear once the script finishes. To make a script's variables persist in your current shell, you'd need to `source` it (`source script.sh` or `. script.sh`) instead of just running it.

## Quoting

```bash
$ echo "this is $variable_name"
this is variable_content

$ echo 'this is $variable_name'
this is $variable_name
```

- **Double quotes `" "`** → dereference variables (expand them)
- **Single quotes `' '`** → treat everything literally, no dereferencing

**Escaping a quote:** `\'` is used so an apostrophe inside a string isn't interpreted as the start/end of a quote.

## Capturing command output

```bash
$ variable_name=$(command)
```

This runs `command` in a subshell (a background shell instance) and stores its output in `variable_name`. This is called **command substitution**.

## Environment variables

Environment variables are variables already defined by the system (e.g. `HOME`, `PATH`, `USER`) that are available to your shell and any programs it runs.

> ⚠️ **Correction:** Being all-uppercase doesn't automatically make a variable an *environment* variable — that's just a naming **convention** so people can visually distinguish them from regular shell variables. What actually makes a variable an environment variable is being **exported** with the `export` command (e.g. `export MY_VAR=value`), which makes it available to child processes. You *can* create your own uppercase variables, but it's considered bad practice since it risks colliding with existing system environment variable names.

```bash
$ env
```

→ Lists all currently set environment variables. (`printenv` does the same thing.)
