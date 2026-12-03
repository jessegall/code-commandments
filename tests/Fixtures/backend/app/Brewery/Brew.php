<?php

namespace Shop\Brewery;

use Closure;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * A brew a brewer writes down step by step: its style, its hops and the kettle it boils in.
 */
final class Brew
{
    private string $style = 'pale';

    /**
     * @var array<string, int>
     */
    private array $hops = [];

    private ?Kettle $kettle = null;

    public function style(string $style): self
    {
        $this->style = match ($style) {
            'stout', 'porter' => 'dark',
            'lager' => 'light',
            default => $style,
        };

        return $this;
    }

    public function hop(string $variety, int $grams): self
    {
        $this->hops[$variety] = ($this->hops[$variety] ?? 0) + $grams;

        return $this;
    }

    /**
     * @param  Closure(Kettle): mixed  $boil
     */
    public function boil(Closure $boil): self
    {
        $boil($this->kettle ??= new Kettle());

        return $this;
    }

    #[Sinful(FlattenedSubject::class)]
    public function fireKettle(): self
    {
        if ($this->kettle instanceof Kettle) {
            $this->kettle->fire();
        }

        return $this;
    }

    #[Sinful(ChainSwitch::class)]
    public function kettleFor(int $litres): Kettle
    {
        $kettle = new Kettle();
        foreach ($this->hops as $grams) {
            $kettle->add(intdiv($grams * $litres, 20));
        }

        return $kettle;
    }

    #[Sinful(NegatedCondition::class)]
    public function unhopped(): bool
    {
        return ! (count($this->hops) > 0);
    }

    public function label(): string
    {
        return sprintf('%s (%d hops)', $this->style, count($this->hops));
    }
}
