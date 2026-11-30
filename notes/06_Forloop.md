# Chapter 6 — For Loop

It allows you to perform a repetitive command for every item in a set.

## Basic Example (Manual Set)

```bash
for current_number in 1 2 4 5 6
do
    echo $current_number
    sleep 1
done

echo "this is outside the loop"
```

Here, in this set we have manually typed all the elements.

## Using a Range

A set can also be written as a range:

```bash
for current_number in {1..10}
do
    echo $current_number
    sleep 1
done

echo "this is outside the loop"
```

## Looping Through a List of Words

```bash
for fruit in apple mango banana
do
    echo "I like $fruit"
done
```

## Looping Through Files

```bash
for file in *.txt
do
    echo "Found file: $file"
done
```

## Quick Notes
- `do` and `done` mark the start and end of the loop body.
- The loop variable (e.g. `current_number`, `fruit`, `file`) changes value on each iteration.
- Anything written after `done` runs outside the loop, only once.