# Chapter 9 — Functions

- **Function**: a named block of commands you can reuse, so you don't repeat the same code again and again.
- **Basic syntax**:
  ```bash
  function_name() {
      # set of commands
  }
  ```
  (the `function` keyword before the name is optional: `function function_name { ... }` also works)
- **Calling a function**: just type its name, like a normal command:
  ```bash
  greet() {
      echo "Hello!"
  }

  greet   # calling it → prints: Hello!
  ```
- **Passing arguments**: use `$1`, `$2`, ... inside the function (like script arguments, but local to the function call):
  ```bash
  greet_user() {
      echo "Hello, $1!"
  }

  greet_user "Shivam"   # → Hello, Shivam!
  ```
- **`$#`**: number of arguments passed; **`$@`**: all arguments as a list:
  ```bash
  show_args() {
      echo "Count: $#"
      echo "All: $@"
  }
  show_args a b c   # Count: 3 | All: a b c
  ```
- **Return value**: `return` sends back a **number** (like an exit code, 0–255, mainly success/failure) — not text. For text, use `echo` and capture it:
  ```bash
  add() {
      echo $(($1 + $2))
  }
  result=$(add 5 3)
  echo "$result"   # 8
  ```
- **Local variables**: use `local` so a variable stays inside the function and doesn't affect the rest of the script:
  ```bash
  my_func() {
      local x=10
      echo "$x"
  }
  ```
- **Why use functions**: makes scripts shorter, easier to read, and easier to fix — write once, call many times.