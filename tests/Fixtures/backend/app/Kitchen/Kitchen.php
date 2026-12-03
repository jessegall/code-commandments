<?php

namespace Shop\Kitchen;

use Closure;
use JesseGall\CodeCommandments\Testing\Fixed;
use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A kitchen preparing one service: the dishes it cooks and the oven it bakes them in.
 */
final class Kitchen
{
    /**
     * @var list<string>
     */
    private array $dishes = [];

    public function __construct(private readonly Oven $oven) {}

    public function cook(string $dish): static
    {
        $this->dishes[] = $dish;

        return $this;
    }

    #[Sinful(ChainSwitch::class)]
    public function oven(): Oven
    {
        return $this->oven;
    }

    /**
     * @param  Closure(Oven): mixed  $steps
     */
    #[Fixed(ChainSwitch::class)]
    #[Fixed(FlattenedSubject::class)]
    public function bake(Closure $steps): static
    {
        $steps($this->oven);

        return $this;
    }

    #[Sinful(FlattenedSubject::class)]
    public function heatOven(int $celsius): static
    {
        $this->oven->heat($celsius);

        return $this;
    }

    #[Righteous(ChainSwitch::class)]
    public function menu(): Menu
    {
        return new Menu($this->dishes);
    }
}
