# Chapter 10 — Case Statement

- **`case`**: lets a script check one variable against many possible values and run different commands for each — cleaner than writing many `if/elif`.
- **Correct syntax** (missing `in` and closing `)` after each pattern):
  ```bash
  case $choice in
      pattern_1) command1 ;;
      pattern_2) command2 ;;
      pattern_3|pattern_4) command3 ;;   # "|" = match either one
      *) command_for_anything_else ;;    # * = default/fallback case
  esac
  ```
- **`;;`**: ends each case block (like `break` — stops checking further patterns once matched).
- **`*)`**: the wildcard/default case — runs if nothing else matched (like `else`).
- **Example**:
  ```bash
  echo "Enter a fruit: "
  read fruit

  case $fruit in
      apple) echo "Apple picked" ;;
      banana) echo "Banana picked" ;;
      mango|orange) echo "Sweet fruit picked" ;;
      *) echo "Unknown fruit" ;;
  esac
  ```
- **Why use it**: good when one variable can have many known values (menus, options, user choices) — easier to read than many `if` checks.