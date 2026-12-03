<?php

namespace Shop\Florist;

use JesseGall\CodeCommandments\Testing\Sinful;
use Shop\Florist\Contracts\BouquetPricerInterface;

/**
 * Prices a bouquet from the season's price of each flower, with a wrapping fee per ten stems.
 */
#[Sinful(LoneImplementationNamedOtherwise::class)]
final readonly class SeasonalBouquetPricer implements BouquetPricerInterface
{
    private const int WRAPPING_PER_TEN = 150;

    /**
     * @param  array<string, int>  $seasonCents
     */
    public function __construct(private array $seasonCents) {}

    public function priceOf(string $flower, int $stems): int
    {
        return $stems * $this->centsOf($flower);
    }

    public function wrappingFor(int $stems): int
    {
        return intdiv($stems + 9, 10) * self::WRAPPING_PER_TEN;
    }

    private function centsOf(string $flower): int
    {
        return $this->seasonCents[$flower] ?? max($this->seasonCents);
    }
}
