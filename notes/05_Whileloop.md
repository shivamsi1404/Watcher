# Chapter 5 — While Loops

A `while` loop repeats a command (or block of commands) **as long as** a given condition remains true. As soon as the condition becomes false, the loop stops.

## Syntax

```bash
while [ condition ]
do
    command
done
```

- `while [ condition ]` — checks the condition before every iteration
- `do ... done` — marks the block of commands to repeat
- The loop keeps running until `[ condition ]` evaluates to false

## Infinite Loop

```bash
while true
do
    echo "This runs forever unless stopped"
done
```

Use `Ctrl + C` to stop it manually, or add a `break` condition inside the loop.

## `break` and `continue`

- `break` — exits the loop immediately
- `continue` — skips the current iteration and moves to the next check

```bash
count=1

while [ $count -le 10 ]
do
    if [ $count -eq 5 ]
    then
        break
    fi
    echo "Count is: $count"
    count=$((count + 1))
done
```

This stops the loop as soon as `count` reaches 5.