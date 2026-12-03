<?php

namespace Shop\Docs;

use JesseGall\CodeCommandments\Testing\Righteous;
use JesseGall\CodeCommandments\Testing\Sinful;

/**
 * The stock a stocktaker counts on each shelf of an aisle.
 */
final class ShelfCount
{
    /**
     * @param  array<string, list<int>>  $shelves
     */
    public function __construct(private readonly array $shelves) {}

    /**
     * Loops over every shelf and adds up what it holds.
     */
    #[Sinful(NarratedSteps::class)]
    public function total(): int
    {
        return array_sum(array_map(array_sum(...), $this->shelves));
    }

    /**
     * The counts of one shelf, as a stocktaker reads them:
     *
     *   shelf A: 4, 2, 7
     *
     * @return list<int>
     */
    #[Righteous(LongComment::class)]
    public function shelf(string $name): array
    {
        return $this->shelves[$name] ?? [];
    }
}
