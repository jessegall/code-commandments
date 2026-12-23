<?php

function add(int $a, int $b, int $c, int $d = 0): int
{
    return $a + $b + $c + $d;
}

final class Greeter
{
    public function greet(string $greeting, string $name): string
    {
        return "{$greeting} {$name}";
    }

    public static function make(string $name): self
    {
        return new self();
    }

    // @contract fact/call/form = "partial"
    // @contract fact/argument/placeholder at 69 = "one"
    public function __construct(private \Closure $later = add(1, 2, ?))
    {
    }

    public function partials(): array
    {
        // @contract fact/call/form = "partial"
        // @contract fact/*/resolvedType on call = {"name":"Closure"}
        // @contract role/call/arguments -> [laterOne, laterHole, laterThree, laterRest]
        // @contract fact/argument/placeholder at 25 = "one"
        // @contract fact/argument/placeholder at 31 = "rest"
        // @label laterOne argument 22
        // @label laterHole argument 25
        // @label laterThree argument 28
        // @label laterRest argument 31
        $later = add(1, ?, 3, ...);
        // @contract fact/call/form = "partial"
        // @contract fact/argument/label at 22 = "c"
        // @contract fact/argument/placeholder at 22 = "one"
        // @contract fact/argument/placeholder at 34 = "rest"
        $named = add(c: ?, a: 1, ...);
        // @contract fact/call/form = "partial"
        // @contract fact/*/resolvedType on call = {"name":"Closure"}
        // @contract role/call/arguments -> [helloGreeting, helloHole]
        // @label helloGreeting argument 31
        // @label helloHole argument 40
        $hello = $this->greet('Hello', ?);
        // @contract fact/call/form = "partial"
        // @contract fact/argument/placeholder = "one"
        $made = self::make(?);

        return [$later, $named, $hello, $made];
    }
}
