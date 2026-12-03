<?php

namespace Shop\Florist\Contracts;

/**
 * What the flowers of a bouquet and their wrapping cost.
 */
interface BouquetPricerInterface
{
    public function priceOf(string $flower, int $stems): int;

    public function wrappingFor(int $stems): int;
}
