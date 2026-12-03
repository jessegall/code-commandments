<?php

namespace Shop\Brewery;

/**
 * The kettle a brew boils in, filled and fired in steps.
 */
final class Kettle
{
    /**
     * @var list<int>
     */
    private array $additions = [];

    public function add(int $grams): static
    {
        $this->additions[] = $grams;

        return $this;
    }

    public function fire(): static
    {
        $this->additions = array_map(fn (int $grams): int => intdiv($grams * 9, 10), $this->additions);

        return $this;
    }

    public function weight(): int
    {
        return array_sum($this->additions);
    }
}
