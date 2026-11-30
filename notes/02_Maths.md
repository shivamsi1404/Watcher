## Chapter 2  Maths

Bash doesn't work like high-level languages that directly add two numbers. Instead, in Bash, if we need to add two numbers, we use:

```bash
$ expr 10 + 40
-> 50
```

**Note:** `*` doesn't work normally — we need to escape it with `\*`.

```bash
$ expr 10 \* 4
-> 40
```

The same could be done with variables.
