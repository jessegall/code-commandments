---
name: code-commandments-shared-flow
description: "Read for PHP work or a Code Commandments finding involving Flow — guard at the top, keep the body flat."
---

# Flow — guard at the top, keep the body flat

## `decided-condition`

A condition that tests again what an early exit above it already decided

Drop the part of a condition that an if above already decided by leaving: after `if (! $a) { return; }`, `$a` is true for the rest of the block.

## `deep-nesting`

A decision sits deep inside other decisions in one function

Flatten with guards that leave early, or extract the inner decision into a function of its own.

## `duplicated-branch-head`

Every branch of an `if`/`else` starts with the same statement: it runs whichever way the condition goes.

A statement every branch starts with belongs before the conditional, written once.

## `duplicated-branch-tail`

Every branch of an `if`/`else` ends with the same statement: it runs whichever way the condition goes.

A statement every branch ends with belongs after the conditional, written once.

## `if-else-ladder`

if/elseif ladder of 4+ branches (should be match/dispatch)

Replace a 4+ branch if/elseif ladder with a `match`, a method on the type, or polymorphic dispatch.

## `inline-argument`

An argument that works something out inline: a call over several lines, a call that builds a string, or work inside an argument of a call spread over several lines

An argument is a value already named: work it out in a private method or a local variable, and pass the result.

## `inline-throw`

`?? throw` fed into a call or dereferenced on the same line (inline throw mid-expression)

Guard at the top with an early `throw`; don't bury a `?? throw` mid-expression feeding further work.

## `loop-inverted-guard`

A loop whose whole body is one `if` (no `else`) around real work: the iteration pushed a level deep behind a condition

Use a `continue` guard so the loop body stays flat; don't wrap the whole body in an `if`.

## `negated-condition`

A not in front of a comparison that has an opposite operator, or in front of an and/or

Write the condition the code means: the opposite comparison instead of a negated one, and each side negated with the operator swapped instead of a negated and/or.

## `nested-closure`

A closure that reads inside out: kept in a local variable, holding another closure, or given to a loop on one side of && or ||

Name the work as a private method and pass it on as a first-class callable, `$this->method(...)`.

## `nested-ternary`

A conditional expression (`a ? b : c`, `b if a else c`) with another inside it: several decisions folded into one expression

Use one conditional expression for one choice; for more, use a `match`/`switch`, a lookup, or guards that return early.

## `non-counting-for`

A `for` loop whose step assigns the next item instead of moving a counter: a walk written as a count

Keep `for` for a counted loop, whose step advances a counter; walk with a `while`, or let the type hand out its own sequence.

## `reassigned-parameter`

A parameter overwritten inside its function, so one name holds the value the caller passed and later a different one.

A parameter keeps the value its caller passed; a new value gets a name of its own.

## `redundant-else`

An `else` after an `if` branch that already left (it returns, throws, breaks or continues): it indents the rest for nothing

Drop the `else` after a branch that returns, throws, continues or breaks; let the rest run at the function's own level.

## `repeated-if-body`

Adjacent ifs that leave the same way, each under its own condition

Write adjacent ifs that do the same thing and leave as one if, with their conditions joined by ||.

## `repeated-leading-condition`

Adjacent ifs whose && conditions start with the same check

Test a check that several adjacent ifs start with once: lift it into one outer if and nest the rest of each condition inside it.

## `short-circuit-statement`

A bare `a && b()` or `a || b()` statement: a short-circuit whose value nothing reads, so the operator is an `if` in disguise

Branch with an `if`; never run work off the right side of a bare `&&`/`||` (`and`/`or`) whose value nothing reads.

## `ternary-statement`

A bare conditional expression as a statement (`cond ? doThis() : doThat()`): its value is never read, so it chooses an action, not a value

Choose an action with `if`/`else`; a conditional expression chooses a value, so never write one whose value nothing reads.

## `ternary-work`

A conditional expression with a branch that does work (a call with arguments)

A conditional expression chooses between plain values; a choice that does work is a small function that returns one branch early and then the other.

## `unnamed-condition`

A condition of three or more parts over two or more objects whose decision has no name

Give a compound condition a name that says what it decides.

## `unreachable-statement`

A statement after one that never completes (a return, throw, break or continue, an if whose every arm leaves, a loop that never ends): it can never run.

Every statement in a block can run; code after the block has left is dead.
